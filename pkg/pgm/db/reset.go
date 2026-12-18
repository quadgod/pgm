package db

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Reset удаляет все миграции из базы данных
func Reset(
	ctx context.Context,
	tx pgx.Tx,
	migrationsTableNameWithSchema string,
) ([]string, error) {
	revertedNames := make([]string, 0)

	dbMigrations, err := GetMigrations(ctx, tx, migrationsTableNameWithSchema)
	if err != nil {
		return nil, err
	}

	if len(dbMigrations) < 1 {
		return revertedNames, nil
	}

	for _, dbMigration := range slices.Backward(dbMigrations) {
		_, err = tx.Exec(ctx, dbMigration.Down)
		if err != nil {
			return nil, err
		}
		revertedNames = append(revertedNames, dbMigration.Name)
	}

	_, err = tx.Exec(ctx, fmt.Sprintf("DELETE FROM %s;", migrationsTableNameWithSchema))
	if err != nil {
		return nil, err
	}

	return revertedNames, err
}

// ResetForTests откатывает все миграции (используется только в тестах)
func ResetForTests(
	ctx context.Context,
	pool *pgxpool.Pool,
	migrationsTableNameWithSchema string,
) error {
	return pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.Serializable}, func(tx pgx.Tx) error {
		_, err := Reset(ctx, tx, migrationsTableNameWithSchema)
		return err
	})
}
