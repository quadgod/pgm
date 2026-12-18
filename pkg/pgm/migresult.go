package pgm

// Указывает, применена миграция или отменена.

// MigrationResultStatus indicates whether a migration was applied or reverted.
type MigrationResultStatus string

const (
	APPLIED  MigrationResultStatus = "applied"
	REVERTED MigrationResultStatus = "reverted"
)

// Содержит имя миграции и результат выполнения.

// MigrationResult records the migration name and outcome.
type MigrationResult struct {
	MigrationName string                `json:"migrationName"`
	Status        MigrationResultStatus `json:"status"`
}
