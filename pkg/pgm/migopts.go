package pgm

// Определяет источник истины при расхождении миграций.

// Priority determines which history takes precedence when migrations differ.
type Priority string

const (
	DB Priority = "db"
	FS Priority = "fs"
)

// Задаёт команду мигратора.

// Command identifies the requested migration operation.
type Command string

const (
	CREATE  Command = "create"
	MIGRATE Command = "migrate"
	DOWN    Command = "down"
)

// Содержит параметры выполнения команды.

// MigratorOptions configures a migration operation.
type MigratorOptions struct {
	Priority              Priority
	Command               Command
	MigrationName         string
	MigrationsDir         string
	MigrationsTableSchema string
	MigrationsTable       string
	ConnectionString      string
}

// Возвращает имя таблицы миграций вместе со схемой.

// MigrationsTableNameWithSchema returns the schema-qualified migration table name.
func (o *MigratorOptions) MigrationsTableNameWithSchema() string {
	return o.MigrationsTableSchema + "." + o.MigrationsTable
}
