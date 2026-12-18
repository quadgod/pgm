package db

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/quadgod/pgm/pkg/pgm"
)

func runDown(ctx context.Context, tx pgx.Tx, migration pgm.Migration) error {
	if _, err := tx.Exec(ctx, migration.Down); err != nil {
		return fmt.Errorf("revert %s migration error - can't execute down sql. %w", migration.Name, err)
	}
	return nil
}

// Откатывает миграцию по SQL из истории базы данных.

// RevertApplied reverts a migration loaded from database history. Down must contain SQL.
func RevertApplied(ctx context.Context, tx pgx.Tx, table string, migration pgm.Migration) (*pgm.MigrationResult, error) {
	if err := runDown(ctx, tx, migration); err != nil {
		return nil, err
	}
	query := fmt.Sprintf("DELETE FROM %s WHERE migration_name = $1", table)
	if _, err := tx.Exec(ctx, query, migration.Name); err != nil {
		return nil, fmt.Errorf("revert %s migration error - can't delete record from migrations table. %w", migration.Name, err)
	}
	return &pgm.MigrationResult{MigrationName: migration.Name, Status: pgm.REVERTED}, nil
}

// Откатывает миграцию по имени.

// RevertMigration looks up and reverts a migration by name.
func RevertMigration(ctx context.Context, tx pgx.Tx, table, name string) (*pgm.MigrationResult, error) {
	query := fmt.Sprintf("SELECT down_sql FROM %s WHERE migration_name = $1", table)
	migration := pgm.Migration{Name: name}
	if err := tx.QueryRow(ctx, query, name).Scan(&migration.Down); err != nil {
		return nil, fmt.Errorf("revert %s migration error - down sql was not found. %w", name, err)
	}
	return RevertApplied(ctx, tx, table, migration)
}

// Откатывает миграции в обратном порядке.

// RevertMigrations reverts the named migrations in reverse order.
func RevertMigrations(ctx context.Context, tx pgx.Tx, table string, names []string) ([]pgm.MigrationResult, error) {
	results := make([]pgm.MigrationResult, 0, len(names))
	for _, name := range slices.Backward(names) {
		result, err := RevertMigration(ctx, tx, table, name)
		if err != nil {
			return nil, err
		}
		results = append(results, *result)
	}
	return results, nil
}
