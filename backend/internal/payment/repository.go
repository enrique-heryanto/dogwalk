package payment

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"

	"dogwalk/internal/platform/postgres"
)

// ErrPaymentNotFound is returned when a booking has no paid payment to act on.
var ErrPaymentNotFound = errors.New("payment not found")

// Every query runs through postgres.Ext, so these writes join the caller's
// transaction (booking's) when there is one.
type sqlxRepository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *sqlxRepository {
	return &sqlxRepository{db: db}
}

func (r *sqlxRepository) Create(ctx context.Context, p NewPayment) error {
	const query = `
		INSERT INTO payments (booking_id, method, amount, status, paid_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := postgres.Ext(ctx, r.db).ExecContext(ctx, query, p.BookingID, p.Method, p.Amount, p.Status, p.PaidAt)
	return err
}

func (r *sqlxRepository) MarkRefunded(ctx context.Context, bookingID int64) (Refunded, error) {
	const query = `
		UPDATE payments SET status = $2
		WHERE booking_id = $1 AND status = $3
		RETURNING amount, method
	`

	var p Refunded
	err := sqlx.GetContext(ctx, postgres.Ext(ctx, r.db), &p, query, bookingID, StatusRefunded, StatusPaid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Refunded{}, ErrPaymentNotFound
		}
		return Refunded{}, err
	}

	return p, nil
}
