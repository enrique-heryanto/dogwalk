package postgres

import (
	"context"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

func Connect(ctx context.Context, databaseURL string) (*sqlx.DB, error) {
	return sqlx.ConnectContext(ctx, "pgx", databaseURL)
}
