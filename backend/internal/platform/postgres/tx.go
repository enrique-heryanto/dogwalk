package postgres

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type txKey struct{}

// TxManager runs a function inside one database transaction. The *sqlx.Tx
// travels in the context rather than as an argument, so a service can span
// several repositories - including another domain's, reached through a
// consumer-declared interface - without any sqlx type crossing a domain
// boundary. Repositories pick it up with Ext.
type TxManager struct {
	db *sqlx.DB
}

func NewTxManager(db *sqlx.DB) *TxManager {
	return &TxManager{db: db}
}

// WithTx commits if fn returns nil and rolls back otherwise (including on
// panic, which is re-raised). A WithTx nested inside another joins the outer
// transaction instead of opening a second one.
func (m *TxManager) WithTx(ctx context.Context, fn func(ctx context.Context) error) (err error) {
	if _, ok := ctx.Value(txKey{}).(*sqlx.Tx); ok {
		return fn(ctx)
	}

	tx, err := m.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()

	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}

// Ext returns the transaction WithTx put in ctx, or db when there is none, so
// a repository method runs the same way standalone or inside a transaction.
func Ext(ctx context.Context, db *sqlx.DB) sqlx.ExtContext {
	if tx, ok := ctx.Value(txKey{}).(*sqlx.Tx); ok {
		return tx
	}
	return db
}
