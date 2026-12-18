package repository

import (
	"context"
	"database/sql"

	"github.com/kelas-cpns/api/internal/database"
)

// DBTX abstracts *sql.DB and *sql.Tx so repositories seamlessly participate in transactions.
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func executor(ctx context.Context, db *sql.DB) DBTX {
	if tx, ok := database.TxFromContext(ctx); ok {
		return tx
	}
	return db
}
