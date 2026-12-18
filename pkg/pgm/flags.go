package pgm

import (
	"errors"
	"fmt"
	"regexp"
)

var validName = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

// Содержит значения аргументов командной строки.

// Flags holds the command-line arguments.
type Flags struct {
	Priority              string
	Command               string
	MigrationName         string
	MigrationsDir         string
	MigrationsTableSchema string
	MigrationsTable       string
	ConnectionString      string
}

// Преобразует аргументы в параметры мигратора.

// ToMigratorOptions converts CLI flags into migration options.
func (f *Flags) ToMigratorOptions() MigratorOptions {
	return MigratorOptions{
		Priority:              Priority(f.Priority),
		Command:               Command(f.Command),
		MigrationName:         f.MigrationName,
		MigrationsDir:         f.MigrationsDir,
		MigrationsTableSchema: f.MigrationsTableSchema,
		MigrationsTable:       f.MigrationsTable,
		ConnectionString:      f.ConnectionString,
	}
}

// Проверяет обязательные аргументы выбранной команды.

// Validate checks the arguments required by the selected command.
func (f *Flags) Validate() error {
	if f.MigrationsDir == "" {
		return errors.New("migrations dir is required")
	}

	priority := Priority(f.Priority)
	if priority != DB && priority != FS {
		return fmt.Errorf("invalid priority. valid values \"%s\" or \"%s\"", DB, FS)
	}

	switch Command(f.Command) {
	case CREATE:
		if !validName.MatchString(f.MigrationName) {
			return errors.New(`migration name might contain only letters, numbers and "_" symbol`)
		}
	case DOWN, MIGRATE:
		if !validName.MatchString(f.MigrationsTableSchema) {
			return errors.New(`migrations table schema might contain only letters, numbers and "_" symbol`)
		}

		if !validName.MatchString(f.MigrationsTable) {
			return errors.New(`migrations table might contain only letters, numbers and "_" symbol`)
		}

		if f.ConnectionString == "" {
			return errors.New("connection string is required")
		}
	default:
		return fmt.Errorf("invalid command. valid cli \"%s\", \"%s\", \"%s\"", CREATE, MIGRATE, DOWN)
	}

	return nil
}
