package chat

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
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
