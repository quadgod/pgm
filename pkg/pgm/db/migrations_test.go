package db

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

type migrationTx struct {
	pgx.Tx
	rows pgx.Rows
}

func (tx migrationTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return tx.rows, nil
}

type failedRows struct {
	pgx.Rows
	err error
}

func (r failedRows) Next() bool { return false }
func (r failedRows) Close()     {}
func (r failedRows) Err() error { return r.err }

func TestGetMigrationsReturnsReadError(t *testing.T) {
	readErr := errors.New("connection lost while reading migrations")
	tx := migrationTx{rows: failedRows{err: readErr}}
	migrations, err := GetMigrations(t.Context(), tx, "public.migrations")
	require.ErrorIs(t, err, readErr)
	require.Nil(t, migrations)
}
