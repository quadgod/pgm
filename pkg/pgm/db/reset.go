package db

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Откатывает все миграции и очищает историю одной командой.

// Reset reverts all migrations and clears their history with a single DELETE.
func Reset(ctx context.Context, tx pgx.Tx, table string) ([]string, error) {
	history, err := GetMigrations(ctx, tx, table)
	if err != nil {
		return nil, err
	}
	if len(history) == 0 {
		return []string{}, nil
	}

	names := make([]string, 0, len(history))
	for _, migration := range slices.Backward(history) {
		if err := runDown(ctx, tx, migration); err != nil {
			return nil, err
		}
		names = append(names, migration.Name)
	}
	if _, err := tx.Exec(ctx, fmt.Sprintf("DELETE FROM %s", table)); err != nil {
		return nil, err
	}
	return names, nil
}

// Откатывает все миграции в отдельной тестовой транзакции.

// ResetForTests reverts all migrations in a separate transaction for tests.
func ResetForTests(ctx context.Context, pool *pgxpool.Pool, table string) error {
	return pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.Serializable}, func(tx pgx.Tx) error {
		_, err := Reset(ctx, tx, table)
		return err
	})
}
