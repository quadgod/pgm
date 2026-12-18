package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/quadgod/pgm/pkg/pgm"
	"github.com/quadgod/pgm/pkg/pgm/db"
)

func withMigrationTx(ctx context.Context, opts *pgm.MigratorOptions, run func(pgx.Tx, string) error) (err error) {
	pool, err := db.Connect(ctx, opts.ConnectionString)
	if err != nil {
		return fmt.Errorf("database connection errors: %w", err)
	}
	defer pool.Close()

	if err := db.EnsureMigrationsTable(ctx, pool, opts.MigrationsTableSchema, opts.MigrationsTable); err != nil {
		return fmt.Errorf("ensure migrations table errors: %w", err)
	}

	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return err
	}
	// Сохраняем обе ошибки, если операция и откат завершились неудачно.
	// Keep both errors if the operation and its rollback fail.
	defer func() {
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			err = errors.Join(err, rollbackErr)
		}
	}()

	table := opts.MigrationsTableNameWithSchema()
	if err := db.LockMigrationsTable(ctx, tx, table); err != nil {
		return fmt.Errorf("lock migrations table error: %w", err)
	}
	if err := run(tx, table); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
