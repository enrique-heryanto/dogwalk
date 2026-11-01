package review

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"

	"dogwalk/internal/platform/postgres"
)

var (
	// ErrBookingNotFound is returned when no booking has both the id and the
	// caller as one of its parties.
	ErrBookingNotFound = errors.New("booking not found")
	ErrUserNotFound    = errors.New("user not found")
	ErrDogNotFound     = errors.New("dog not found")
)

// Every query runs through postgres.Ext, so it joins the service's
// transaction when there is one.
//
// The review flags on bookings (owner_reviewed_at, walker_reviewed_at) are
// read and written here directly: booking already depends on this domain for
// its review gate, so going back through booking would be a cycle.
type sqlxRepository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *sqlxRepository {
	return &sqlxRepository{db: db}
}

func (r *sqlxRepository) ext(ctx context.Context) sqlx.ExtContext {
	return postgres.Ext(ctx, r.db)
}

// LockBooking row-locks a booking the user is a party to until the
// surrounding transaction ends, so two submissions for the same side run
// one at a time and the second sees the first's flag.
func (r *sqlxRepository) LockBooking(ctx context.Context, bookingID, userID int64) (Booking, error) {
	const query = `
		SELECT id, owner_id, walker_id, dog_id, status, owner_reviewed_at, walker_reviewed_at
		FROM bookings
		WHERE id = $1 AND $2 IN (owner_id, walker_id)
		FOR UPDATE
	`

	var b Booking
	if err := sqlx.GetContext(ctx, r.ext(ctx), &b, query, bookingID, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Booking{}, ErrBookingNotFound
		}
		return Booking{}, err
	}

	return b, nil
}

func (r *sqlxRepository) Create(ctx context.Context, n NewReview) (Review, error) {
	const query = `
		INSERT INTO reviews (booking_id, reviewer_id, reviewee_id, reviewee_role, rating, comment)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	var row struct {
		ID        int64     `db:"id"`
		CreatedAt time.Time `db:"created_at"`
	}
	err := sqlx.GetContext(ctx, r.ext(ctx), &row, query,
		n.BookingID, n.ReviewerID, n.RevieweeID, n.RevieweeRole, n.Rating, n.Comment,
	)
	if err != nil {
		return Review{}, err
	}

	return Review{
		ID:           row.ID,
		BookingID:    n.BookingID,
		ReviewerID:   n.ReviewerID,
		RevieweeID:   n.RevieweeID,
		RevieweeRole: n.RevieweeRole,
		Rating:       n.Rating,
		Comment:      n.Comment,
		CreatedAt:    row.CreatedAt,
	}, nil
}

func (r *sqlxRepository) CreateDogReview(ctx context.Context, n NewDogReview) (DogReview, error) {
	const query = `
		INSERT INTO dog_reviews (booking_id, reviewer_id, dog_id, rating, comment)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	var row struct {
		ID        int64     `db:"id"`
		CreatedAt time.Time `db:"created_at"`
	}
	err := sqlx.GetContext(ctx, r.ext(ctx), &row, query,
		n.BookingID, n.ReviewerID, n.DogID, n.Rating, n.Comment,
	)
	if err != nil {
		return DogReview{}, err
	}

	return DogReview{
		ID:         row.ID,
		BookingID:  n.BookingID,
		ReviewerID: n.ReviewerID,
		DogID:      n.DogID,
		Rating:     n.Rating,
		Comment:    n.Comment,
		CreatedAt:  row.CreatedAt,
	}, nil
}

// MarkReviewed sets side's review flag on the booking. now() is the
// transaction's start time, so it matches the created_at of the review rows
// written alongside it.
func (r *sqlxRepository) MarkReviewed(ctx context.Context, bookingID int64, side Side) error {
	// column is always one of these two literals, never caller input.
	column := "owner_reviewed_at"
	if side == SideWalker {
		column = "walker_reviewed_at"
	}
	query := `UPDATE bookings SET ` + column + ` = now(), updated_at = now() WHERE id = $1`

	res, err := r.ext(ctx).ExecContext(ctx, query, bookingID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrBookingNotFound
	}

	return nil
}

// HasPendingReview reports whether the user has a completed booking, on
// either side, whose review from them is still missing. Each branch is
// answered from its partial "review due" index.
func (r *sqlxRepository) HasPendingReview(ctx context.Context, userID int64) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1 FROM bookings
			WHERE owner_id = $1 AND status = 'completed' AND owner_reviewed_at IS NULL
		) OR EXISTS (
			SELECT 1 FROM bookings
			WHERE walker_id = $1 AND status = 'completed' AND walker_reviewed_at IS NULL
		)
	`

	var pending bool
	if err := sqlx.GetContext(ctx, r.ext(ctx), &pending, query, userID); err != nil {
		return false, err
	}

	return pending, nil
}

// Summary aggregates the reviews the user received in one role. Starting
// from users makes one query tell an unknown user (no row) from one with no
// reviews in that role (a count of 0 and a NULL average). The role filter
// sits in the ON clause, not WHERE, so it narrows the joined reviews without
// dropping the user row.
func (r *sqlxRepository) Summary(ctx context.Context, revieweeID int64, role string) (Summary, error) {
	const query = `
		SELECT COUNT(r.id) AS review_count, ROUND(AVG(r.rating), 1)::float8 AS average_rating
		FROM users AS u
		LEFT JOIN reviews AS r ON r.reviewee_id = u.id AND r.reviewee_role = $2
		WHERE u.id = $1
		GROUP BY u.id
	`
	return r.summary(ctx, query, ErrUserNotFound, revieweeID, role)
}

// DogSummary is Summary for a dog. A soft-deleted dog still counts: its
// reviews are walk history.
func (r *sqlxRepository) DogSummary(ctx context.Context, dogID int64) (Summary, error) {
	const query = `
		SELECT COUNT(r.id) AS review_count, ROUND(AVG(r.rating), 1)::float8 AS average_rating
		FROM dogs AS d
		LEFT JOIN dog_reviews AS r ON r.dog_id = d.id
		WHERE d.id = $1
		GROUP BY d.id
	`
	return r.summary(ctx, query, ErrDogNotFound, dogID)
}

func (r *sqlxRepository) summary(ctx context.Context, query string, notFound error, args ...any) (Summary, error) {
	var s Summary
	if err := sqlx.GetContext(ctx, r.ext(ctx), &s, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Summary{}, notFound
		}
		return Summary{}, err
	}

	return s, nil
}

// ListByReviewee returns up to limit of the reviews the user received in
// one role with an id below before, newest first.
func (r *sqlxRepository) ListByReviewee(ctx context.Context, revieweeID int64, role string, before int64, limit int) ([]ListedReview, error) {
	const query = `
		SELECT r.id, r.booking_id, r.reviewer_id, r.reviewee_id, r.reviewee_role, r.rating, r.comment, r.created_at,
		       u.name AS reviewer_name, u.avatar_path AS reviewer_avatar_path
		FROM reviews AS r
		JOIN users AS u ON u.id = r.reviewer_id
		WHERE r.reviewee_id = $1 AND r.reviewee_role = $2 AND r.id < $3
		ORDER BY r.id DESC
		LIMIT $4
	`

	var reviews []ListedReview
	if err := sqlx.SelectContext(ctx, r.ext(ctx), &reviews, query, revieweeID, role, before, limit); err != nil {
		return nil, err
	}

	return reviews, nil
}

// ListByDog is ListByReviewee for a dog's reviews.
func (r *sqlxRepository) ListByDog(ctx context.Context, dogID, before int64, limit int) ([]ListedDogReview, error) {
	const query = `
		SELECT r.id, r.booking_id, r.reviewer_id, r.dog_id, r.rating, r.comment, r.created_at,
		       u.name AS reviewer_name, u.avatar_path AS reviewer_avatar_path
		FROM dog_reviews AS r
		JOIN users AS u ON u.id = r.reviewer_id
		WHERE r.dog_id = $1 AND r.id < $2
		ORDER BY r.id DESC
		LIMIT $3
	`

	var reviews []ListedDogReview
	if err := sqlx.SelectContext(ctx, r.ext(ctx), &reviews, query, dogID, before, limit); err != nil {
		return nil, err
	}

	return reviews, nil
}
