package cli

import (
	"fmt"
	"net/url"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/quadgod/pgm/pkg/pgm"
	"github.com/quadgod/pgm/pkg/pgm/db"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func testOptions(t *testing.T, connStr, database string, priority pgm.Priority) *pgm.MigratorOptions {
	t.Helper()
	dsn, err := url.Parse(connStr)
	require.NoError(t, err)
	dsn.Path = "/" + database
	flags := pgm.Flags{
		Command:               "migrate",
		ConnectionString:      dsn.String(),
		Priority:              string(priority),
		MigrationsDir:         t.TempDir(),
		MigrationsTableSchema: "jobs",
		MigrationsTable:       "migrations",
	}
	require.NoError(t, flags.Validate())
	return new(flags.ToMigratorOptions())
}

func testPool(t *testing.T, opts *pgm.MigratorOptions) *pgxpool.Pool {
	t.Helper()
	pool, err := db.Connect(t.Context(), opts.ConnectionString)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	return pool
}

func createMigration(t *testing.T, dir, name, table string) *pgm.Migration {
	t.Helper()
	migration, err := CreateMigrationFile(&pgm.MigratorOptions{MigrationsDir: dir, MigrationName: name})
	require.NoError(t, err)
	up := fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS test; CREATE TABLE test.%s (id SERIAL PRIMARY KEY);", table)
	down := fmt.Sprintf("DROP TABLE test.%s;", table)
	require.NoError(t, os.WriteFile(migration.Up, []byte(up), 0o600))
	require.NoError(t, os.WriteFile(migration.Down, []byte(down), 0o600))
	return migration
}

func removeMigration(t *testing.T, m *pgm.Migration) {
	t.Helper()
	require.NoError(t, os.Remove(m.Up))
	require.NoError(t, os.Remove(m.Down))
}

func checkTables(t *testing.T, pool *pgxpool.Pool, schema string, names ...string) {
	t.Helper()
	tables, err := db.Tables(t.Context(), pool, schema)
	require.NoError(t, err)
	require.Len(t, tables, len(names))
	for i, name := range names {
		require.Equal(t, db.TableInfo{TableSchema: schema, TableName: name}, tables[i])
	}
}

func checkMigrate(t *testing.T, opts *pgm.MigratorOptions, expected ...pgm.MigrationResult) {
	t.Helper()
	results, err := Migrate(t.Context(), opts)
	require.NoError(t, err)
	require.NotNil(t, results)
	require.Len(t, results, len(expected))
	for i, result := range results {
		require.Equal(t, expected[i], result)
	}
}

func applied(m *pgm.Migration) pgm.MigrationResult {
	return pgm.MigrationResult{MigrationName: m.Name, Status: pgm.APPLIED}
}

func reverted(m *pgm.Migration) pgm.MigrationResult {
	return pgm.MigrationResult{MigrationName: m.Name, Status: pgm.REVERTED}
}

func Test_Migrate(t *testing.T) {
	ctx := t.Context()
	container, err := postgres.Run(ctx, "postgres:19.0",
		postgres.WithDatabase("test_db"),
		postgres.WithUsername("user"),
		postgres.WithPassword("password"),
		postgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, container)
	require.NoError(t, err)
	connStr, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	t.Run("create a missing database and roll back the last migration", func(t *testing.T) {
		opts := testOptions(t, connStr, "pgm-new-db", pgm.DB)
		opts.MigrationsTableSchema = "public"
		m := createMigration(t, opts.MigrationsDir, "initial", "example")
		checkMigrate(t, opts, applied(m))
		result, err := Down(t.Context(), opts)
		require.NoError(t, err)
		require.Equal(t, reverted(m), *result)
		checkTables(t, testPool(t, opts), "test")
		_, err = Down(t.Context(), opts)
		require.EqualError(t, err, "migrations not found")
	})

	t.Run("rollback on SQL error and reset from an empty directory", func(t *testing.T) {
		opts := testOptions(t, connStr, "rollback_test", pgm.DB)
		first := createMigration(t, opts.MigrationsDir, "first", "example")
		second := createMigration(t, opts.MigrationsDir, "second", "example")
		results, err := Migrate(t.Context(), opts)
		require.ErrorContains(t, err, "42P07")
		require.Nil(t, results)
		pool := testPool(t, opts)
		checkTables(t, pool, "test")

		removeMigration(t, second)
		checkMigrate(t, opts, applied(first))
		opts.MigrationsDir = t.TempDir()
		createMigration(t, opts.MigrationsDir, "different", "other")
		_, err = Migrate(t.Context(), opts)
		require.ErrorContains(t, err, "migrations are not the same")
		checkTables(t, pool, "test", "example")
		opts.MigrationsDir = t.TempDir()
		opts.Priority = pgm.FS
		checkMigrate(t, opts, reverted(first))
		checkMigrate(t, opts)
		checkTables(t, pool, "test")
	})

	t.Run("db keeps extra history and down reverts only the latest stored migration", func(t *testing.T) {
		opts := testOptions(t, connStr, "history_test", pgm.DB)
		first := createMigration(t, opts.MigrationsDir, "first", "older")
		second := createMigration(t, opts.MigrationsDir, "second", "newer")
		checkMigrate(t, opts, applied(first), applied(second))
		removeMigration(t, second)
		checkMigrate(t, opts)
		opts.MigrationsDir = t.TempDir()
		checkMigrate(t, opts)
		for _, m := range []*pgm.Migration{second, first} {
			result, err := Down(t.Context(), opts)
			require.NoError(t, err)
			require.Equal(t, reverted(m), *result)
		}
	})

	t.Run("failed replacement restores reverted migrations", func(t *testing.T) {
		opts := testOptions(t, connStr, "replace_test", pgm.FS)
		original := createMigration(t, opts.MigrationsDir, "original", "original")
		checkMigrate(t, opts, applied(original))
		opts.MigrationsDir = t.TempDir()
		replacement := createMigration(t, opts.MigrationsDir, "replacement", "replacement")
		require.NoError(t, os.WriteFile(replacement.Up, []byte("SELECT 1/0;"), 0o600))
		results, err := Migrate(t.Context(), opts)
		require.ErrorContains(t, err, "22012")
		require.Nil(t, results)
		result, err := Down(t.Context(), opts)
		require.NoError(t, err)
		require.Equal(t, reverted(original), *result)
	})

	t.Run("failed rollback keeps the entire history", func(t *testing.T) {
		opts := testOptions(t, connStr, "failed_down", pgm.FS)
		first := createMigration(t, opts.MigrationsDir, "first", "older")
		second := createMigration(t, opts.MigrationsDir, "second", "newer")
		require.NoError(t, os.WriteFile(first.Down, []byte("SELECT 1/0;"), 0o600))
		checkMigrate(t, opts, applied(first), applied(second))

		opts.MigrationsDir = t.TempDir()
		results, err := Migrate(t.Context(), opts)
		require.ErrorContains(t, err, "22012")
		require.Nil(t, results)
		pool := testPool(t, opts)
		checkTables(t, pool, "test", "newer", "older")
		result, err := Down(t.Context(), opts)
		require.NoError(t, err)
		require.Equal(t, reverted(second), *result)
		result, err = Down(t.Context(), opts)
		require.ErrorContains(t, err, "22012")
		require.Nil(t, result)
		checkTables(t, pool, "test", "older")
	})

	t.Run("should apply 2 migrations", func(t *testing.T) {
		opts := testOptions(t, connStr, "test_db", pgm.DB)
		first := createMigration(t, opts.MigrationsDir, "first", "table1")
		second := createMigration(t, opts.MigrationsDir, "second", "table2")
		checkMigrate(t, opts, applied(first), applied(second))
		checkMigrate(t, opts)
		pool := testPool(t, opts)
		checkTables(t, pool, opts.MigrationsTableSchema, opts.MigrationsTable)
		checkTables(t, pool, "test", "table1", "table2")
		require.NoError(t, db.ResetForTests(t.Context(), pool, opts.MigrationsTableNameWithSchema()))
		checkTables(t, pool, "test")
	})

	t.Run("should test fs priority", func(t *testing.T) {
		opts := testOptions(t, connStr, "fs_test", pgm.FS)
		first := createMigration(t, opts.MigrationsDir, "first", "table1")
		second := createMigration(t, opts.MigrationsDir, "second", "table2")
		third := createMigration(t, opts.MigrationsDir, "third", "table3")
		checkMigrate(t, opts, applied(first), applied(second), applied(third))

		// Заменяем две последние миграции одной новой.
		// Replace the last two migrations with a new one.
		removeMigration(t, second)
		removeMigration(t, third)
		fourth := createMigration(t, opts.MigrationsDir, "fourth", "table4")
		checkMigrate(t, opts, reverted(third), reverted(second), applied(fourth))
		pool := testPool(t, opts)
		checkTables(t, pool, "test", "table1", "table4")

		err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
			names := []string{first.Name, fourth.Name}
			results, err := db.RevertMigrations(t.Context(), tx, opts.MigrationsTableNameWithSchema(), names)
			if err == nil {
				require.Equal(t, []pgm.MigrationResult{reverted(fourth), reverted(first)}, results)
			}
			return err
		})
		require.NoError(t, err)
		checkTables(t, pool, "test")
	})
}
