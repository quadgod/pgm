package cli

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/quadgod/pgm/pkg/pgm"
	"github.com/quadgod/pgm/pkg/pgm/db"
)

// Откатывает последнюю применённую миграцию.

// Down reverts the last applied migration using the SQL stored in the database.
func Down(ctx context.Context, opts *pgm.MigratorOptions) (*pgm.MigrationResult, error) {
	var result *pgm.MigrationResult
	err := withMigrationTx(ctx, opts, func(tx pgx.Tx, table string) error {
		last, err := db.LastMigration(ctx, tx, table)
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("migrations not found")
		}
		if err != nil {
			return err
		}
		result, err = db.RevertApplied(ctx, tx, table, last)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
