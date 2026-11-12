package earning

import (
	"context"

	"github.com/jmoiron/sqlx"

	"dogwalk/internal/platform/postgres"
)

// Every query runs through postgres.Ext, so Create joins booking's
// transaction: an earning is written with the transition that earned it, or
// not at all.
type sqlxRepository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *sqlxRepository {
	return &sqlxRepository{db: db}
}

func (r *sqlxRepository) Create(ctx context.Context, n NewEarning) error {
	const query = `
		INSERT INTO walker_earnings (walker_id, booking_id, kind, gross_amount, fee_amount, penalty_amount, amount)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := postgres.Ext(ctx, r.db).ExecContext(ctx, query,
		n.WalkerID, n.BookingID, n.Kind, n.GrossAmount, n.FeeAmount, n.PenaltyAmount, n.Amount,
	)
	return err
}

// Totals sums the walker's whole ledger, answered from the walker index
// alone (it includes amount).
func (r *sqlxRepository) Totals(ctx context.Context, walkerID int64) (Totals, error) {
	const query = `
		SELECT COALESCE(SUM(amount), 0) AS total, COUNT(*) AS count
		FROM walker_earnings
		WHERE walker_id = $1
	`

	var t Totals
	if err := sqlx.GetContext(ctx, postgres.Ext(ctx, r.db), &t, query, walkerID); err != nil {
		return Totals{}, err
	}

	return t, nil
}

// ListByWalker returns up to limit of the walker's earnings with an id below
// before, newest first: the ledger is append-only, so id order is insert
// order. The dog join keeps deleted dogs: they're still part of the walk's
// history.
func (r *sqlxRepository) ListByWalker(ctx context.Context, walkerID, before int64, limit int) ([]ListedEarning, error) {
	const query = `
		SELECT e.id, e.booking_id, e.kind, e.gross_amount, e.fee_amount, e.penalty_amount, e.amount, e.created_at,
		       b.code AS booking_code, b.scheduled_at, d.name AS dog_name, o.name AS owner_name
		FROM walker_earnings AS e
		JOIN bookings AS b ON b.id = e.booking_id
		JOIN dogs AS d ON d.id = b.dog_id
		JOIN users AS o ON o.id = b.owner_id
		WHERE e.walker_id = $1 AND e.id < $2
		ORDER BY e.id DESC
		LIMIT $3
	`

	earnings := []ListedEarning{}
	if err := sqlx.SelectContext(ctx, postgres.Ext(ctx, r.db), &earnings, query, walkerID, before, limit); err != nil {
		return nil, err
	}

	return earnings, nil
}
