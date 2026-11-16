package notification

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
)

type sqlxRepository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *sqlxRepository {
	return &sqlxRepository{db: db}
}

// Upsert keys on endpoint: one browser has one subscription, so registering it
// again (possibly as another user) replaces the row instead of duplicating it.
func (r *sqlxRepository) Upsert(ctx context.Context, s NewSubscription) error {
	const query = `
		INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (endpoint) DO UPDATE
		SET user_id = EXCLUDED.user_id, p256dh = EXCLUDED.p256dh, auth = EXCLUDED.auth
	`
	_, err := r.db.ExecContext(ctx, query, s.UserID, s.Endpoint, s.P256dh, s.Auth)
	return err
}

// Delete only removes userID's own row; anyone else's endpoint is a no-op.
func (r *sqlxRepository) Delete(ctx context.Context, userID int64, endpoint string) error {
	const query = `DELETE FROM push_subscriptions WHERE endpoint = $1 AND user_id = $2`
	_, err := r.db.ExecContext(ctx, query, endpoint, userID)
	return err
}

func (r *sqlxRepository) ListIDsByUser(ctx context.Context, userID int64) ([]int64, error) {
	var ids []int64
	err := r.db.SelectContext(ctx, &ids, `SELECT id FROM push_subscriptions WHERE user_id = $1`, userID)
	return ids, err
}

// GetByID reports found = false when the row is gone (unsubscribed, or
// dropped after the push service said the endpoint expired).
func (r *sqlxRepository) GetByID(ctx context.Context, id int64) (Subscription, bool, error) {
	var sub Subscription
	err := r.db.GetContext(ctx, &sub,
		`SELECT id, user_id, endpoint, p256dh, auth FROM push_subscriptions WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Subscription{}, false, nil
	}
	if err != nil {
		return Subscription{}, false, err
	}
	return sub, true, nil
}

func (r *sqlxRepository) DeleteByID(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE id = $1`, id)
	return err
}
