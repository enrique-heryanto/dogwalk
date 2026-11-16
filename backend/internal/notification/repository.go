package notification

import (
	"context"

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
