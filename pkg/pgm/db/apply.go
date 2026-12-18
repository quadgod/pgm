package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Применяет миграцию и сохраняет SQL для отката.

// ApplyMigration applies a migration and stores its rollback SQL.
func ApplyMigration(
	ctx context.Context,
	tx pgx.Tx,
	migrationName string,
	migrationsTableNameWithSchema string,
	upSql string,
	downSql string,
) error {
	if _, err := tx.Exec(ctx, upSql); err != nil {
		return err
	}

	query := fmt.Sprintf(`INSERT INTO %s (migration_name, created_at, down_sql)
		VALUES ($1, CURRENT_TIMESTAMP(3), $2)`, migrationsTableNameWithSchema)
	_, err := tx.Exec(ctx, query, migrationName, downSql)
	return err
}
