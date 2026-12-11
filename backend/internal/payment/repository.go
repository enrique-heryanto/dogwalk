package payment

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"

	"dogwalk/internal/platform/postgres"
)

// ErrPaymentNotFound is returned when no payment matches the lookup.
var ErrPaymentNotFound = errors.New("payment not found")

const paymentColumns = `
	id, booking_id, provider, checkout_ref, payment_ref, checkout_url, amount,
	currency, status, paid_at, refunded_at, refunded_amount, created_at, updated_at
`

// Every query runs through postgres.Ext, so these writes join the caller's
// transaction (booking's) when there is one.
type sqlxRepository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *sqlxRepository {
	return &sqlxRepository{db: db}
}

func (r *sqlxRepository) ext(ctx context.Context) sqlx.ExtContext {
	return postgres.Ext(ctx, r.db)
}

func (r *sqlxRepository) Create(ctx context.Context, n NewPayment) (Payment, error) {
	const query = `
		INSERT INTO payments (booking_id, provider, checkout_ref, checkout_url, amount, currency, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	var row struct {
		ID        int64     `db:"id"`
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
	}
	err := sqlx.GetContext(ctx, r.ext(ctx), &row, query,
		n.BookingID, n.Provider, n.CheckoutRef, n.CheckoutURL, n.Amount, n.Currency, n.Status,
	)
	if err != nil {
		return Payment{}, err
	}

	return Payment{
		ID:          row.ID,
		BookingID:   n.BookingID,
		Provider:    n.Provider,
		CheckoutRef: n.CheckoutRef,
		CheckoutURL: n.CheckoutURL,
		Amount:      n.Amount,
		Currency:    n.Currency,
		Status:      n.Status,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}, nil
}

// FindLive returns the booking's open or paid attempt. The partial unique
// index guarantees there's at most one.
func (r *sqlxRepository) FindLive(ctx context.Context, bookingID int64) (Payment, error) {
	const query = `SELECT ` + paymentColumns + ` FROM payments WHERE booking_id = $1 AND status IN ('pending', 'paid')`
	return r.getOne(ctx, query, bookingID)
}

func (r *sqlxRepository) GetByCheckoutRef(ctx context.Context, provider, checkoutRef string) (Payment, error) {
	const query = `SELECT ` + paymentColumns + ` FROM payments WHERE provider = $1 AND checkout_ref = $2`
	return r.getOne(ctx, query, provider, checkoutRef)
}

func (r *sqlxRepository) getOne(ctx context.Context, query string, args ...any) (Payment, error) {
	var p Payment
	if err := sqlx.GetContext(ctx, r.ext(ctx), &p, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Payment{}, ErrPaymentNotFound
		}
		return Payment{}, err
	}

	return p, nil
}

func (r *sqlxRepository) SetPaymentRef(ctx context.Context, id int64, paymentRef string) error {
	const query = `UPDATE payments SET payment_ref = $2, updated_at = now() WHERE id = $1`

	_, err := r.ext(ctx).ExecContext(ctx, query, id, paymentRef)
	return err
}

// MarkPaid moves a pending attempt to paid. It reports false when the
// attempt wasn't pending - a repeated webhook for an attempt already handled.
func (r *sqlxRepository) MarkPaid(ctx context.Context, id int64, paidAt time.Time) (bool, error) {
	const query = `
		UPDATE payments SET status = 'paid', paid_at = $2, updated_at = now()
		WHERE id = $1 AND status = 'pending'
	`
	return r.execChanged(ctx, query, id, paidAt)
}

// MarkExpired moves a pending attempt to expired; it's a no-op otherwise.
func (r *sqlxRepository) MarkExpired(ctx context.Context, id int64) error {
	const query = `UPDATE payments SET status = 'expired', updated_at = now() WHERE id = $1 AND status = 'pending'`

	_, err := r.ext(ctx).ExecContext(ctx, query, id)
	return err
}

func (r *sqlxRepository) MarkRefunded(ctx context.Context, id, amount int64, refundedAt time.Time) (bool, error) {
	const query = `
		UPDATE payments SET status = 'refunded', refunded_at = $2, refunded_amount = $3, updated_at = now()
		WHERE id = $1 AND status = 'paid'
	`
	return r.execChanged(ctx, query, id, refundedAt, amount)
}

func (r *sqlxRepository) execChanged(ctx context.Context, query string, args ...any) (bool, error) {
	res, err := r.ext(ctx).ExecContext(ctx, query, args...)
	if err != nil {
		return false, err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}

	return n > 0, nil
}

// CreateTask queues a provider call for after commit; it joins the caller's
// transaction, so the task exists only if the change that caused it commits.
func (r *sqlxRepository) CreateTask(ctx context.Context, paymentID int64, kind string, amount *int64) error {
	const query = `
		INSERT INTO payment_tasks (payment_id, kind, amount, status, attempts, run_at)
		VALUES ($1, $2, $3, 'pending', 0, now())
	`
	_, err := r.ext(ctx).ExecContext(ctx, query, paymentID, kind, amount)
	return err
}

// ClaimTasks takes up to limit due tasks and leases them: run_at moves lease
// ahead, so no other worker claims them meanwhile, and a worker that dies
// mid-call leaves them to be retried once the lease runs out. SKIP LOCKED
// lets several workers claim side by side. It's one statement, so no
// transaction stays open across the provider calls that follow.
func (r *sqlxRepository) ClaimTasks(ctx context.Context, limit int, lease time.Duration) ([]Task, error) {
	const query = `
		UPDATE payment_tasks t
		SET attempts = t.attempts + 1, run_at = now() + $2 * interval '1 second', updated_at = now()
		FROM payments p
		WHERE p.id = t.payment_id AND t.id IN (
			SELECT id FROM payment_tasks
			WHERE status = 'pending' AND run_at <= now()
			ORDER BY run_at
			LIMIT $1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING t.id, t.payment_id, t.kind, t.amount, t.attempts,
		          p.booking_id, p.provider, p.checkout_ref, p.payment_ref
	`
	var tasks []Task
	err := sqlx.SelectContext(ctx, r.ext(ctx), &tasks, query, limit, lease.Seconds())
	return tasks, err
}

func (r *sqlxRepository) FinishTask(ctx context.Context, id int64) error {
	const query = `UPDATE payment_tasks SET status = 'done', last_error = NULL, updated_at = now() WHERE id = $1`

	_, err := r.ext(ctx).ExecContext(ctx, query, id)
	return err
}

// RetryTask leaves the task pending, due again after delay (by the database's
// clock, the same one ClaimTasks compares against).
func (r *sqlxRepository) RetryTask(ctx context.Context, id int64, delay time.Duration, lastError string) error {
	const query = `UPDATE payment_tasks SET run_at = now() + $2 * interval '1 second', last_error = $3, updated_at = now() WHERE id = $1`

	_, err := r.ext(ctx).ExecContext(ctx, query, id, delay.Seconds(), lastError)
	return err
}

func (r *sqlxRepository) FailTask(ctx context.Context, id int64, lastError string) error {
	const query = `UPDATE payment_tasks SET status = 'failed', last_error = $2, updated_at = now() WHERE id = $1`

	_, err := r.ext(ctx).ExecContext(ctx, query, id, lastError)
	return err
}
