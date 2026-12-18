package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Блокирует таблицу миграций до завершения транзакции.

// LockMigrationsTable locks the migration table until the transaction ends.
func LockMigrationsTable(ctx context.Context, tx pgx.Tx, migrationsTableNameWithSchema string) error {
	_, err := tx.Exec(ctx, fmt.Sprintf(
		"LOCK TABLE %s IN ACCESS EXCLUSIVE MODE",
		migrationsTableNameWithSchema,
	))

	return err
}
