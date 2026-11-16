package chat

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"

	"dogwalk/pkg/pagination"
)

// ErrBookingNotFound is returned when no booking has both the id and the
// caller as one of its parties.
var ErrBookingNotFound = errors.New("booking not found")

// bookings is read directly, like review does: chat only needs the parties
// and the timestamps that close the thread.
type sqlxRepository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *sqlxRepository {
	return &sqlxRepository{db: db}
}

func (r *sqlxRepository) GetBooking(ctx context.Context, bookingID, userID int64) (Booking, error) {
	const query = `
		SELECT id, owner_id, walker_id, status, paid_at, ended_at, cancelled_at
		FROM bookings
		WHERE id = $1 AND $2 IN (owner_id, walker_id)
	`

	var b Booking
	if err := r.db.GetContext(ctx, &b, query, bookingID, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Booking{}, ErrBookingNotFound
		}
		return Booking{}, err
	}

	return b, nil
}

func (r *sqlxRepository) Create(ctx context.Context, n NewMessage) (Message, error) {
	const query = `
		INSERT INTO messages (booking_id, sender_id, body, image_url)
		VALUES ($1, $2, $3, $4)
		RETURNING id, sent_at
	`

	var row struct {
		ID     int64     `db:"id"`
		SentAt time.Time `db:"sent_at"`
	}
	if err := r.db.GetContext(ctx, &row, query, n.BookingID, n.SenderID, n.Body, n.ImagePath); err != nil {
		return Message{}, err
	}

	return Message{
		ID:        row.ID,
		BookingID: n.BookingID,
		SenderID:  n.SenderID,
		Body:      n.Body,
		ImagePath: n.ImagePath,
		SentAt:    row.SentAt,
	}, nil
}

// ListMessages returns up to limit of the booking's messages with an id
// below before, newest first: messages are append-only, so id order is send
// order. The caller has already checked the booking is theirs.
func (r *sqlxRepository) ListMessages(ctx context.Context, bookingID, before int64, limit int) ([]Message, error) {
	const query = `
		SELECT id, booking_id, sender_id, body, image_url, sent_at, read_at
		FROM messages
		WHERE booking_id = $1 AND id < $2
		ORDER BY id DESC
		LIMIT $3
	`

	messages := []Message{}
	if err := r.db.SelectContext(ctx, &messages, query, bookingID, before, limit); err != nil {
		return nil, err
	}

	return messages, nil
}

// MarkRead sets read_at to at on every unread message in the booking that
// readerID didn't send, up to and including id upTo, and returns how many
// it marked. Rows already read are skipped, so a repeated call marks none.
func (r *sqlxRepository) MarkRead(ctx context.Context, bookingID, readerID, upTo int64, at time.Time) (int64, error) {
	const query = `
		UPDATE messages SET read_at = $4
		WHERE booking_id = $1 AND sender_id <> $2 AND read_at IS NULL AND id <= $3
	`

	res, err := r.db.ExecContext(ctx, query, bookingID, readerID, upTo, at)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// openChatFilter is chatOpen (service.go) in SQL, with the cutoff (now minus
// chatOpenAfter) as $2. Keep the two in step.
const openChatFilter = `(status IN ('` + statusPending + `', '` + statusConfirmed + `', '` + statusInProgress + `')
	OR (status = '` + statusCompleted + `' AND ended_at > $2)
	OR (status = '` + statusCancelled + `' AND paid_at IS NOT NULL AND cancelled_at > $2))`

// openBookings is the caller's ($1) bookings with an open chat (cutoff $2),
// scheduled after since ($3). Each side is its own branch, like booking's
// ListPast, so it range-scans its (side_id, scheduled_at DESC, id DESC) index
// over recent bookings only. A walker only sees paid bookings. UNION ALL
// can't duplicate a row: nobody can book themselves.
var openBookings = openBookingsBranch(`owner_id = $1`) + ` UNION ALL ` + openBookingsBranch(`walker_id = $1 AND paid_at IS NOT NULL`)

func openBookingsBranch(side string) string {
	return `(SELECT id, code, status, scheduled_at, paid_at, owner_id, walker_id, dog_id FROM bookings
		WHERE ` + side + ` AND scheduled_at > $3 AND ` + openChatFilter + `)`
}

// ListChats returns up to limit of userID's open chats (cutoff = now -
// chatOpenAfter), latest activity first, starting after before (nil: from
// the latest). Only bookings scheduled after since (now - listWindow) are
// read: no booking scheduled earlier can still have an open chat.
//
// The activity sort key is computed, so every page works out all open chats
// (openBookings) before cutting; the expiry keeps that set small.
//
// shortcut: since relies on the minute workers (no-show cancel, auto end)
// running; if they stall past workerLag, a stuck booking's chat drops off the
// list (still sendable). Index live bookings by status if that ever matters.
func (r *sqlxRepository) ListChats(ctx context.Context, userID int64, cutoff, since time.Time, before *pagination.TimeID, limit int) ([]ListedChat, error) {
	args := []any{userID, cutoff, since, limit}
	after := ""
	if before != nil {
		after = `WHERE (COALESCE(m.sent_at, b.paid_at), b.id) < ($5, $6)`
		args = append(args, before.At, before.ID)
	}
	// The page is cut before the counterpart, dog and unread count are
	// joined, so those run per listed chat, not per open chat.
	query := `
		SELECT p.booking_id, p.code, p.status, p.scheduled_at,
		       u.id AS "counterpart.id", u.name AS "counterpart.name", u.avatar_path AS "counterpart.avatar_path",
		       d.id AS "dog.id", d.name AS "dog.name", d.avatar_path AS "dog.avatar_path",
		       p.last_id, p.last_sender_id, p.last_body, p.last_image_url, p.last_sent_at, p.last_read_at,
		       unread.n AS unread_count, p.activity_at
		FROM (
			SELECT b.id AS booking_id, b.code, b.status, b.scheduled_at, b.owner_id, b.walker_id, b.dog_id,
			       m.id AS last_id, m.sender_id AS last_sender_id, m.body AS last_body,
			       m.image_url AS last_image_url, m.sent_at AS last_sent_at, m.read_at AS last_read_at,
			       COALESCE(m.sent_at, b.paid_at) AS activity_at
			FROM (` + openBookings + `) AS b
			LEFT JOIN LATERAL (
				SELECT id, sender_id, body, image_url, sent_at, read_at FROM messages
				WHERE booking_id = b.id ORDER BY id DESC LIMIT 1
			) AS m ON true
			` + after + `
			ORDER BY activity_at DESC, b.id DESC
			LIMIT $4
		) AS p
		JOIN users AS u ON u.id = CASE WHEN p.owner_id = $1 THEN p.walker_id ELSE p.owner_id END
		JOIN dogs AS d ON d.id = p.dog_id
		CROSS JOIN LATERAL (
			SELECT count(*) AS n FROM messages
			WHERE booking_id = p.booking_id AND read_at IS NULL AND sender_id <> $1
		) AS unread
		ORDER BY p.activity_at DESC, p.booking_id DESC
	`

	var chats []ListedChat
	if err := r.db.SelectContext(ctx, &chats, query, args...); err != nil {
		return nil, err
	}

	return chats, nil
}

// CountUnread counts the messages waiting on userID across their open chats
// (same cutoff and since as ListChats). The per-booking count(*) in LATERAL
// can't be flattened into a join, so it always probes messages_unread_idx
// once per open booking; a plain join can be planned from that index
// instead, i.e. over every unread message in the system.
func (r *sqlxRepository) CountUnread(ctx context.Context, userID int64, cutoff, since time.Time) (int, error) {
	query := `
		SELECT COALESCE(sum(unread.n), 0)::bigint FROM (` + openBookings + `) AS b
		CROSS JOIN LATERAL (
			SELECT count(*) AS n FROM messages
			WHERE booking_id = b.id AND read_at IS NULL AND sender_id <> $1
		) AS unread
	`

	var n int
	if err := r.db.GetContext(ctx, &n, query, userID, cutoff, since); err != nil {
		return 0, err
	}

	return n, nil
}
