package cli

import (
	"context"
	"fmt"
	"os"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/quadgod/pgm/pkg/pgm"
	"github.com/quadgod/pgm/pkg/pgm/db"
	"github.com/quadgod/pgm/pkg/pgm/fs"
)

// Применяет миграции с учётом выбранного приоритета.

// Migrate reconciles migration files and database history in one transaction.
func Migrate(ctx context.Context, opts *pgm.MigratorOptions) ([]pgm.MigrationResult, error) {
	files, err := fs.ReadMigrationsDir(opts.MigrationsDir)
	if err != nil {
		return nil, err
	}

	results := make([]pgm.MigrationResult, 0)
	err = withMigrationTx(ctx, opts, func(tx pgx.Tx, table string) error {
		if opts.Priority == pgm.FS && len(files) == 0 {
			names, err := db.Reset(ctx, tx, table)
			if err != nil {
				return err
			}
			for _, name := range names {
				results = append(results, pgm.MigrationResult{MigrationName: name, Status: pgm.REVERTED})
			}
			return nil
		}

		history, err := db.GetMigrations(ctx, tx, table)
		if err != nil {
			return err
		}
		revert, apply, err := planMigrations(opts.Priority, history, files)
		if err != nil {
			return err
		}
		for _, migration := range slices.Backward(revert) {
			result, err := db.RevertApplied(ctx, tx, table, migration)
			if err != nil {
				return err
			}
			results = append(results, *result)
		}
		for _, migration := range apply {
			if err := applyFile(ctx, tx, table, migration); err != nil {
				return err
			}
			results = append(results, pgm.MigrationResult{MigrationName: migration.Name, Status: pgm.APPLIED})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

func planMigrations(priority pgm.Priority, history, files []pgm.Migration) (revert, apply []pgm.Migration, err error) {
	i := 0
	for i < min(len(history), len(files)) && history[i].Name == files[i].Name {
		i++
	}

	switch priority {
	case pgm.DB:
		if i < len(history) && i < len(files) {
			return nil, nil, fmt.Errorf("migrations are not the same in file system and db. %s != %s", history[i].Name, files[i].Name)
		}
		return nil, files[i:], nil
	case pgm.FS:
		return history[i:], files[i:], nil
	default:
		return nil, nil, fmt.Errorf("unknown priority %s", priority)
	}
}

func applyFile(ctx context.Context, tx pgx.Tx, table string, migration pgm.Migration) error {
	up, err := os.ReadFile(migration.Up)
	if err != nil {
		return err
	}
	down, err := os.ReadFile(migration.Down)
	if err != nil {
		return err
	}
	return db.ApplyMigration(ctx, tx, migration.Name, table, string(up), string(down))
}
