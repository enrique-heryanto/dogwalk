// Package postgres wraps sqlx (over the pgx/v5 stdlib driver) for the repositories.
//
// Connect builds a *sqlx.DB from DATABASE_URL. The sqlx.ExtContext interface
// (Exec, Query, QueryRow, Get, Select) is satisfied by both *sqlx.DB and
// *sqlx.Tx so a repository can run inside or outside a transaction without
// knowing which. WithTx(ctx, db, fn) starts a transaction and commits or
// rolls back around fn; services call it when a use case spans several
// repositories (e.g. accepting a request creates a booking and updates the
// request).
//
// This is the only package besides */repository.go allowed to import sqlx/pgx.
package postgres
