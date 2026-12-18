package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/quadgod/pgm/pkg/pgm"
)

// Получает последнюю миграцию в порядке имён.

// LastMigration returns the last migration by name, or pgx.ErrNoRows for empty history.
func LastMigration(ctx context.Context, tx pgx.Tx, table string) (pgm.Migration, error) {
	query := fmt.Sprintf("SELECT migration_name, down_sql FROM %s ORDER BY migration_name DESC LIMIT 1", table)
	var migration pgm.Migration
	err := tx.QueryRow(ctx, query).Scan(&migration.Name, &migration.Down)
	return migration, err
}

// Считывает историю миграций из базы данных.

// GetMigrations returns applied migrations in ascending name order.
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
