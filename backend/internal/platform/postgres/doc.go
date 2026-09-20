// Package postgres wraps pgx/v5 for the repositories.
//
// Connect builds a pgxpool.Pool from DATABASE_URL. The DB interface (Exec,
// Query, QueryRow) is satisfied by both *pgxpool.Pool and pgx.Tx so a
// repository can run inside or outside a transaction without knowing which.
// WithTx(ctx, pool, fn) starts a transaction and commits or rolls back around
// fn; services call it when a use case spans several repositories
// (e.g. accepting a request creates a booking and updates the request).
//
// This is the only package besides */repository.go allowed to import pgx.
package postgres
