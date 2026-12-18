package cli

import (
	"github.com/quadgod/pgm/pkg/pgm"
	"github.com/quadgod/pgm/pkg/pgm/fs"
)

// Создаёт пару файлов миграции.

// CreateMigrationFile creates the up and down files for a migration.
func CreateMigrationFile(opts *pgm.MigratorOptions) (*pgm.Migration, error) {
	return fs.CreateMigration(opts.MigrationsDir, opts.MigrationName)
}
