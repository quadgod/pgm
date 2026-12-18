package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/quadgod/pgm/pkg/pgm"
)

// GetMigrations считывает список миграций из базы данных
func GetMigrations(ctx context.Context, tx pgx.Tx, migTbl string) ([]pgm.Migration, error) {
	rows, err := tx.Query(ctx, fmt.Sprintf(
		`SELECT migration_name, down_sql FROM %s ORDER BY migration_name ASC;`,
		migTbl,
	))

	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (pgm.Migration, error) {
		var migration pgm.Migration
		err := row.Scan(&migration.Name, &migration.Down)
		return migration, err
	})
}
