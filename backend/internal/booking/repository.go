package booking

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"

	"dogwalk/internal/platform/postgres"
	"dogwalk/pkg/pagination"
)

var (
	// ErrWalkerNotFound is returned when the id isn't a walker's, or the
	// walker has no walker profile.
	ErrWalkerNotFound = errors.New("walker not found")
	// ErrDogNotFound is returned when the dog isn't the owner's or was removed.
	ErrDogNotFound = errors.New("dog not found")
	// ErrBookingNotFound is returned when no booking matches both the id and
	// the caller's side of it - see partyFilter.
	ErrBookingNotFound = errors.New("booking not found")
	// ErrCodeTaken is returned when a generated booking code collides with an
	// existing one; the caller retries with a fresh code.
	ErrCodeTaken = errors.New("booking code taken")
)

const bookingColumns = `
	id, code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
	address, latitude, longitude, instructions, total_price,
	requested_at, payment_deadline_at, paid_at, acceptance_deadline_at, responded_at,
	start_code, start_failures, owner_missing_at, started_at, ended_at, ended_by, end_reminded_at, end_photo_path, early_end_reason,
	cancelled_at, cancellation_reason, cancelled_by, refund_amount, is_late, owner_reviewed_at, walker_reviewed_at, created_at, updated_at
`

// Every query runs through postgres.Ext, so it joins the service's
// transaction when there is one.
type sqlxRepository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *sqlxRepository {
	return &sqlxRepository{db: db}
}

func (r *sqlxRepository) ext(ctx context.Context) sqlx.ExtContext {
	return postgres.Ext(ctx, r.db)
}

// LockOwner serializes one owner's booking creations until the transaction
// ends, so their WaitingCount checks run one at a time. It's an advisory lock,
// not a lock on the owner's users row: LockWalker row-locks users too, and
// two accounts booking each other at once would take those rows in opposite
// orders and deadlock. The key is the bare owner id; it's the only advisory
// lock in the app, so a future one needs the two-key form to avoid colliding.
func (r *sqlxRepository) LockOwner(ctx context.Context, ownerID int64) error {
	_, err := r.ext(ctx).ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, ownerID)
	return err
}

// WaitingCount counts the owner's bookings awaiting payment or awaiting the
// walker whose window hasn't lapsed (those two halves of liveOverlap). A
// separate statement after LockOwner, for the same snapshot reason as
// LockDog's busy check.
func (r *sqlxRepository) WaitingCount(ctx context.Context, ownerID int64, cutoffs HoldCutoffs) (int, error) {
	const query = `
		SELECT count(*) FROM bookings
		WHERE owner_id = $1 AND status IN ('awaiting_payment', 'pending') AND (
		      (status = 'awaiting_payment' AND payment_deadline_at > $3)
		   OR (status = 'pending' AND acceptance_deadline_at > $2)
		)
	`

	var n int
	if err := sqlx.GetContext(ctx, r.ext(ctx), &n, query, ownerID, cutoffs.Pending, cutoffs.Unpaid); err != nil {
		return 0, err
	}

	return n, nil
}

// LockWalker finds the walker being booked: any user with a walker profile
// (there are no roles), so without one it's ErrWalkerNotFound. Whether the
// profile is accepting bookings is returned for the caller to check.
//
// It row-locks the walker until the surrounding transaction ends, so
// concurrent bookings of the same walker run their availability check one
// at a time. FOR NO KEY UPDATE rather than FOR UPDATE: it still conflicts
// with itself, but not with the key-share lock that inserting a row
// referencing this user (a message, another domain's FK) takes. The walker
// profile row is locked too, so the walker switching accepting_bookings off
// waits for a booking already past this check to commit.
func (r *sqlxRepository) LockWalker(ctx context.Context, walkerID int64) (Walker, error) {
	const query = `
		SELECT u.id, u.latitude, u.longitude, wp.service_radius_km, wp.accepting_bookings
		FROM users AS u
		JOIN walker_profiles AS wp ON wp.user_id = u.id
		WHERE u.id = $1
		FOR NO KEY UPDATE
	`

	var w Walker
	if err := sqlx.GetContext(ctx, r.ext(ctx), &w, query, walkerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Walker{}, ErrWalkerNotFound
		}
		return Walker{}, err
	}

	return w, nil
}

// LockDog returns the walk length of one of the owner's active dogs, else
// ErrDogNotFound. Like LockWalker it row-locks until the transaction ends, so
// two bookings of the same dog with different walkers run their DogBusy
// check one at a time. Always taken after LockWalker, so the order is fixed.
//
// The busy check stays a separate statement after this one: a check inside
// this query would use the snapshot from before the lock wait and miss the
// booking the lock holder just committed.
func (r *sqlxRepository) LockDog(ctx context.Context, ownerID, dogID int64) (int, error) {
	const query = `
		SELECT avg_walk_time_minutes FROM dogs
		WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL
		FOR NO KEY UPDATE
	`

	var minutes int
	if err := sqlx.GetContext(ctx, r.ext(ctx), &minutes, query, dogID, ownerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrDogNotFound
		}
		return 0, err
	}

	return minutes, nil
}

func (r *sqlxRepository) WalkerBusy(ctx context.Context, walkerID int64, slot Slot, cutoffs HoldCutoffs) (bool, error) {
	return r.slotHeld(ctx, "walker_id", walkerID, slot, cutoffs)
}

func (r *sqlxRepository) DogBusy(ctx context.Context, dogID int64, slot Slot, cutoffs HoldCutoffs) (bool, error) {
	return r.slotHeld(ctx, "dog_id", dogID, slot, cutoffs)
}

// liveOverlap matches a booking that holds its slot and overlaps the one in
// $2 (start) .. $3 (end), with the HoldCutoffs in $4 (pending) and $5
// (unpaid); $1 is left to the caller's id filter. A booking is live while
// it's awaiting payment or awaiting the walker and that window hasn't lapsed,
// and from confirmed until the walk is over. The deadlines are compared here
// rather than relying on the expiry worker, so a lapsed hold frees the slot
// immediately. The status list matches the partial bookings_*_active_idx
// indexes, so they apply.
const liveOverlap = `
	status IN ('awaiting_payment', 'pending', 'confirmed', 'in_progress')
	AND scheduled_at < $3
	AND scheduled_at + make_interval(mins => duration_minutes) > $2
	AND (
	      (status = 'awaiting_payment' AND payment_deadline_at > $5)
	   OR (status = 'pending' AND acceptance_deadline_at > $4)
	   OR status IN ('confirmed', 'in_progress')
	)
`

// BusyWalkers is WalkerBusy for many walkers at once: the ones among
// walkerIDs that a live booking holds during slot.
func (r *sqlxRepository) BusyWalkers(ctx context.Context, walkerIDs []int64, slot Slot, cutoffs HoldCutoffs) ([]int64, error) {
	const query = `
		SELECT DISTINCT walker_id FROM bookings
		WHERE walker_id = ANY($1) AND ` + liveOverlap

	var busy []int64
	if err := sqlx.SelectContext(ctx, r.ext(ctx), &busy, query, walkerIDs, slot.Start, slot.End, cutoffs.Pending, cutoffs.Unpaid); err != nil {
		return nil, err
	}

	return busy, nil
}

// slotHeld reports whether a live booking (see liveOverlap) on column = id
// overlaps slot.
//
// column is always one of the two literals above, never caller input.
func (r *sqlxRepository) slotHeld(ctx context.Context, column string, id int64, slot Slot, cutoffs HoldCutoffs) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1 FROM bookings
			WHERE ` + column + ` = $1 AND ` + liveOverlap + `
		)
	`

	var held bool
	if err := sqlx.GetContext(ctx, r.ext(ctx), &held, query, id, slot.Start, slot.End, cutoffs.Pending, cutoffs.Unpaid); err != nil {
		return false, err
	}

	return held, nil
}

// Create inserts the booking, or reports ErrCodeTaken on a code collision.
// ON CONFLICT DO NOTHING rather than catching the unique violation: an error
// would abort the surrounding transaction, while an empty RETURNING leaves
// it usable for the retry.
func (r *sqlxRepository) Create(ctx context.Context, n NewBooking) (Booking, error) {
	const query = `
		INSERT INTO bookings (
			code, owner_id, walker_id, dog_id, status, scheduled_at, duration_minutes,
			address, latitude, longitude, instructions, total_price, requested_at,
			payment_deadline_at, is_late, start_failures
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, 0)
		ON CONFLICT (code) DO NOTHING
		RETURNING id, created_at, updated_at
	`

	var row struct {
		ID        int64     `db:"id"`
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
	}
	err := sqlx.GetContext(ctx, r.ext(ctx), &row, query,
		n.Code, n.OwnerID, n.WalkerID, n.DogID, n.Status, n.ScheduledAt, n.DurationMinutes,
		n.Address, n.Latitude, n.Longitude, n.Instructions, n.TotalPrice, n.RequestedAt,
		n.PaymentDeadlineAt, n.IsLate,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Booking{}, ErrCodeTaken
		}
		return Booking{}, err
	}

	return Booking{
		ID:                row.ID,
		Code:              n.Code,
		OwnerID:           n.OwnerID,
		WalkerID:          n.WalkerID,
		DogID:             n.DogID,
		Status:            n.Status,
		ScheduledAt:       n.ScheduledAt,
		DurationMinutes:   n.DurationMinutes,
		Address:           n.Address,
		Latitude:          n.Latitude,
		Longitude:         n.Longitude,
		Instructions:      n.Instructions,
		TotalPrice:        n.TotalPrice,
		RequestedAt:       n.RequestedAt,
		PaymentDeadlineAt: n.PaymentDeadlineAt,
		IsLate:            n.IsLate,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	}, nil
}

// partyFilter scopes a booking lookup to the caller's side of it, with the
// caller's id as placeholder $n. A walker only ever sees paid bookings: an
// unpaid one is the owner's private draft, and stays invisible even after
// it's cancelled or its payment window lapses.
func partyFilter(p Party, n string) string {
	if p == PartyWalker {
		return "walker_id = $" + n + " AND paid_at IS NOT NULL"
	}
	return "owner_id = $" + n
}

// Get returns a booking the caller can see from either side (the same
// visibility as List), with its owner, walker and dog.
func (r *sqlxRepository) Get(ctx context.Context, userID, id int64) (ListedBooking, error) {
	query := listedQuery(`id = $1 AND ((` + partyFilter(PartyOwner, "2") + `) OR (` +
		partyFilter(PartyWalker, "2") + `))`)

	var b ListedBooking
	if err := sqlx.GetContext(ctx, r.ext(ctx), &b, query, id, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ListedBooking{}, ErrBookingNotFound
		}
		return ListedBooking{}, err
	}

	return b, nil
}

// GetForUpdate is Get plus a row lock held until the surrounding transaction
// ends, so the status check and the transition that follows can't race
// another transition (or the expiry sweep) on the same booking.
func (r *sqlxRepository) GetForUpdate(ctx context.Context, p Party, userID, id int64) (Booking, error) {
	query := `SELECT ` + bookingColumns + ` FROM bookings WHERE id = $1 AND ` + partyFilter(p, "2") + ` FOR UPDATE`
	return r.getOne(ctx, query, id, userID)
}

// GetForUpdateByID locks a booking by id alone, for system-driven changes
// (a payment webhook, the expiry worker) that act for no particular user.
func (r *sqlxRepository) GetForUpdateByID(ctx context.Context, id int64) (Booking, error) {
	const query = `SELECT ` + bookingColumns + ` FROM bookings WHERE id = $1 FOR UPDATE`
	return r.getOne(ctx, query, id)
}

// GetForUpdateByIDSkipLocked is GetForUpdateByID for the worker sweeps: a
// booking another worker already holds is skipped (ErrBookingNotFound), not
// waited on, so parallel workers spread over the batch instead of queueing
// behind each other's Stripe calls.
func (r *sqlxRepository) GetForUpdateByIDSkipLocked(ctx context.Context, id int64) (Booking, error) {
	const query = `SELECT ` + bookingColumns + ` FROM bookings WHERE id = $1 FOR UPDATE SKIP LOCKED`
	return r.getOne(ctx, query, id)
}

func (r *sqlxRepository) getOne(ctx context.Context, query string, args ...any) (Booking, error) {
	var b Booking
	if err := sqlx.GetContext(ctx, r.ext(ctx), &b, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Booking{}, ErrBookingNotFound
		}
		return Booking{}, err
	}

	return b, nil
}

// listedQuery selects the bookings matching where, each with its owner,
// walker and dog (see listedFrom).
func listedQuery(where string) string {
	return listedFrom(`SELECT ` + bookingColumns + ` FROM bookings WHERE ` + where)
}

// listedFrom joins the owner, walker and dog onto the bookings source
// selects. The source is a subquery, so bookingColumns and its filters stay
// unqualified. The dog join keeps deleted dogs: their bookings are still
// history.
func listedFrom(source string) string {
	return `
		SELECT b.*,
		       o.id AS "owner.id", o.name AS "owner.name", o.avatar_path AS "owner.avatar_path",
		       w.id AS "walker.id", w.name AS "walker.name", w.avatar_path AS "walker.avatar_path",
		       d.id AS "dog.id", d.name AS "dog.name", d.breed AS "dog.breed", d.avatar_path AS "dog.avatar_path"
		FROM (` + source + `) AS b
		JOIN users AS o ON o.id = b.owner_id
		JOIN users AS w ON w.id = b.walker_id
		JOIN dogs AS d ON d.id = b.dog_id
	`
}

// activeFilter matches the bookings still needing the caller on side p: not
// finished yet, or completed but not yet reviewed from that side. There are
// only ever a few (the review gate blocks new ones while reviews are due),
// so ListActive returns them all; everything else is ListPast's.
func activeFilter(p Party) string {
	reviewed := "owner_reviewed_at"
	if p == PartyWalker {
		reviewed = "walker_reviewed_at"
	}
	return `status IN ('` + StatusAwaitingPayment + `', '` + StatusPending + `', '` + StatusConfirmed + `', '` +
		StatusInProgress + `') OR (status = '` + StatusCompleted + `' AND ` + reviewed + ` IS NULL)`
}

// ListActive returns the caller's active bookings (activeFilter) from both
// sides: the ones they made, plus the paid ones sent to them as walker (the
// same visibility partyFilter applies per side). Unordered: the client
// sorts them per section.
func (r *sqlxRepository) ListActive(ctx context.Context, userID int64) ([]ListedBooking, error) {
	query := listedQuery(
		`(` + partyFilter(PartyOwner, "1") + ` AND (` + activeFilter(PartyOwner) + `)) OR ` +
			`(` + partyFilter(PartyWalker, "1") + ` AND (` + activeFilter(PartyWalker) + `))`)

	var bookings []ListedBooking
	if err := sqlx.SelectContext(ctx, r.ext(ctx), &bookings, query, userID); err != nil {
		return nil, err
	}

	return bookings, nil
}

// ListPast returns up to limit of the caller's bookings that aren't active,
// from both sides, latest walk first, starting after before (nil: from the
// latest). Each side is its own branch so it walks its (side_id,
// scheduled_at DESC, id DESC) index and stops after limit rows; an OR of
// the two would fetch every match and sort. UNION ALL can't duplicate a
// row: nobody can book themselves.
func (r *sqlxRepository) ListPast(ctx context.Context, userID int64, before *pagination.TimeID, limit int) ([]ListedBooking, error) {
	args := []any{userID, limit}
	after := ""
	if before != nil {
		after = ` AND (scheduled_at, id) < ($3, $4)`
		args = append(args, before.At, before.ID)
	}
	const order = ` ORDER BY scheduled_at DESC, id DESC LIMIT $2`
	branch := func(p Party) string {
		return `(SELECT ` + bookingColumns + ` FROM bookings WHERE ` + partyFilter(p, "1") +
			` AND NOT (` + activeFilter(p) + `)` + after + order + `)`
	}
	query := listedFrom(branch(PartyOwner)+` UNION ALL `+branch(PartyWalker)) +
		`ORDER BY b.scheduled_at DESC, b.id DESC LIMIT $2`

	var bookings []ListedBooking
	if err := sqlx.SelectContext(ctx, r.ext(ctx), &bookings, query, args...); err != nil {
		return nil, err
	}

	return bookings, nil
}

// UpdateState writes the lifecycle columns a transition changes. Everything
// it sets is already on b, so only updated_at is read back. The review flags
// belong to review and are never written here.
func (r *sqlxRepository) UpdateState(ctx context.Context, b Booking) (time.Time, error) {
	const query = `
		UPDATE bookings
		SET status = $2, paid_at = $3, acceptance_deadline_at = $4, responded_at = $5,
		    start_code = $6, cancelled_at = $7, started_at = $8, ended_at = $9,
		    end_photo_path = $10, early_end_reason = $11, cancellation_reason = $12,
		    cancelled_by = $13, refund_amount = $14, is_late = $15,
		    ended_by = $16, end_reminded_at = $17, owner_missing_at = $18, start_failures = $19, updated_at = now()
		WHERE id = $1
		RETURNING updated_at
	`

	var updatedAt time.Time
	err := sqlx.GetContext(ctx, r.ext(ctx), &updatedAt, query,
		b.ID, b.Status, b.PaidAt, b.AcceptanceDeadlineAt, b.RespondedAt,
		b.StartCode, b.CancelledAt, b.StartedAt, b.EndedAt,
		b.EndPhotoPath, b.EarlyEndReason, b.CancellationReason,
		b.CancelledBy, b.RefundAmount, b.IsLate,
		b.EndedBy, b.EndRemindedAt, b.OwnerMissingAt, b.StartFailures,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return time.Time{}, ErrBookingNotFound
		}
		return time.Time{}, err
	}

	return updatedAt, nil
}

// ListLapsedUnpaid returns up to limit unpaid bookings whose payment
// deadline is at or before cutoff, oldest first.
func (r *sqlxRepository) ListLapsedUnpaid(ctx context.Context, cutoff time.Time, limit int) ([]int64, error) {
	const query = `
		SELECT id FROM bookings
		WHERE status = 'awaiting_payment' AND payment_deadline_at <= $1
		ORDER BY payment_deadline_at
		LIMIT $2
	`
	return r.selectIDs(ctx, query, cutoff, limit)
}

// ListLapsedPending returns up to limit paid bookings whose acceptance
// window closed at or before cutoff, oldest first.
func (r *sqlxRepository) ListLapsedPending(ctx context.Context, cutoff time.Time, limit int) ([]int64, error) {
	const query = `
		SELECT id FROM bookings
		WHERE status = 'pending' AND acceptance_deadline_at <= $1
		ORDER BY acceptance_deadline_at
		LIMIT $2
	`
	return r.selectIDs(ctx, query, cutoff, limit)
}

// ListLate returns up to limit confirmed walks scheduled at or before
// cutoff that aren't flagged late yet, oldest first.
func (r *sqlxRepository) ListLate(ctx context.Context, cutoff time.Time, limit int) ([]int64, error) {
	const query = `
		SELECT id FROM bookings
		WHERE status = 'confirmed' AND NOT is_late AND owner_missing_at IS NULL AND scheduled_at <= $1
		ORDER BY scheduled_at
		LIMIT $2
	`
	return r.selectIDs(ctx, query, cutoff, limit)
}

// ListNoShows returns up to limit confirmed walks that can no longer start
// as of cutoff, oldest first: their slot (scheduled_at + duration_minutes)
// ended, or the owner was reported missing at least ownerWait ago. The bare
// scheduled_at bound lets bookings_confirmed_idx narrow the scan (an owner
// is only reported missing after scheduled_at).
func (r *sqlxRepository) ListNoShows(ctx context.Context, cutoff time.Time, ownerWait time.Duration, limit int) ([]int64, error) {
	const query = `
		SELECT id FROM bookings
		WHERE status = 'confirmed' AND scheduled_at <= $1
		  AND (scheduled_at + make_interval(mins => duration_minutes) <= $1
		       OR owner_missing_at + make_interval(secs => $2) <= $1)
		ORDER BY scheduled_at
		LIMIT $3
	`
	return r.selectIDs(ctx, query, cutoff, ownerWait.Seconds(), limit)
}

// ListUnreminded returns up to limit walks in progress, not yet reminded,
// that started at least their duration plus grace before cutoff, oldest
// first.
func (r *sqlxRepository) ListUnreminded(ctx context.Context, cutoff time.Time, grace time.Duration, limit int) ([]int64, error) {
	const query = `
		SELECT id FROM bookings
		WHERE status = 'in_progress' AND end_reminded_at IS NULL
		  AND started_at + make_interval(mins => duration_minutes, secs => $2) <= $1
		ORDER BY started_at
		LIMIT $3
	`
	return r.selectIDs(ctx, query, cutoff, grace.Seconds(), limit)
}

// ListOverdueEnds returns up to limit walks in progress that started at
// least factor times their duration before cutoff, oldest first.
func (r *sqlxRepository) ListOverdueEnds(ctx context.Context, cutoff time.Time, factor, limit int) ([]int64, error) {
	const query = `
		SELECT id FROM bookings
		WHERE status = 'in_progress'
		  AND started_at + make_interval(mins => duration_minutes * $2) <= $1
		ORDER BY started_at
		LIMIT $3
	`
	return r.selectIDs(ctx, query, cutoff, factor, limit)
}

func (r *sqlxRepository) selectIDs(ctx context.Context, query string, args ...any) ([]int64, error) {
	var ids []int64
	if err := sqlx.SelectContext(ctx, r.ext(ctx), &ids, query, args...); err != nil {
		return nil, err
	}

	return ids, nil
}
