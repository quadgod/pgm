package cli

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"

	"github.com/quadgod/pgm/pkg/pgm"
	"github.com/quadgod/pgm/pkg/pgm/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func genUpSql(table string) string {
	return fmt.Sprintf(`
		CREATE SCHEMA IF NOT EXISTS test;
		CREATE TABLE test.%s (
			"id"            SERIAL PRIMARY KEY,
			"active"        BOOLEAN
		);
	`, table)
}

func genDownSql(table string) string {
	return fmt.Sprintf("DROP TABLE test.%s;", table)
}

func genMigration(migrationsDir string, migrationName string, tableName string) (*pgm.Migration, error) {
	migration, err := CreateMigrationFile(&pgm.MigratorOptions{
		MigrationsDir: migrationsDir,
		MigrationName: migrationName,
	})

	if err != nil {
		return nil, err
	}

	upSql := genUpSql(tableName)
	if err = os.WriteFile(migration.Up, []byte(upSql), 0755); err != nil {
		return nil, err
	}

	downSql := genDownSql(tableName)
	if err = os.WriteFile(migration.Down, []byte(downSql), 0755); err != nil {
		return nil, err
	}

	return migration, nil
}

func Test_Migrate(t *testing.T) {
	ctx := t.Context()

	postgresContainer, err := postgres.Run(ctx,
		"postgres:19.0",
		postgres.WithDatabase("test_db"),
		postgres.WithUsername("user"),
		postgres.WithPassword("password"),
		postgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, postgresContainer)
	if err != nil {
		t.Fatalf("failed to start container: %s", err)
	}

	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")

	if err != nil {
		t.Fatalf("unable to build connection string: %v", err)
	}

	t.Run("create a missing database and roll back the last migration", func(t *testing.T) {
		ctx := t.Context()
		dsn, err := url.Parse(connStr)
		require.NoError(t, err)
		dsn.Path = "/pgm-new-db"
		opts := &pgm.MigratorOptions{
			ConnectionString:      dsn.String(),
			Priority:              pgm.DB,
			MigrationsDir:         t.TempDir(),
			MigrationsTableSchema: "public",
			MigrationsTable:       "migrations",
		}
		migration, err := genMigration(opts.MigrationsDir, "initial", "example")
		require.NoError(t, err)
		applied, err := Migrate(ctx, opts)
		require.NoError(t, err)
		require.Len(t, applied, 1)

		reverted, err := Down(ctx, opts)
		require.NoError(t, err)
		require.Equal(t, &pgm.MigrationResult{MigrationName: migration.Name, Status: pgm.REVERTED}, reverted)
		pool, err := db.Connect(ctx, opts.ConnectionString)
		require.NoError(t, err)
		defer pool.Close()
		tables, err := db.Tables(ctx, pool, "test")
		require.NoError(t, err)
		require.Empty(t, tables)

		_, err = Down(ctx, opts)
		require.EqualError(t, err, "migrations not found")
	})

	t.Run("rollback on SQL error and reset from an empty directory", func(t *testing.T) {
		ctx := t.Context()
		flags := pgm.Flags{
			Command:               "migrate",
			ConnectionString:      connStr,
			Priority:              "db",
			MigrationsDir:         t.TempDir(),
			MigrationsTableSchema: "rollback_test",
			MigrationsTable:       "migrations",
		}
		require.NoError(t, flags.Validate())
		opts := flags.ToMigratorOptions()
		first, err := genMigration(opts.MigrationsDir, "first", "example")
		require.NoError(t, err)
		second, err := genMigration(opts.MigrationsDir, "second", "example")
		require.NoError(t, err)
		_, err = Migrate(ctx, &opts)
		require.ErrorContains(t, err, "42P07") // duplicate_table

		pool, err := db.Connect(ctx, connStr)
		require.NoError(t, err)
		defer pool.Close()
		tables, err := db.Tables(ctx, pool, "test")
		require.NoError(t, err)
		require.Empty(t, tables)

		require.NoError(t, os.Remove(second.Up))
		require.NoError(t, os.Remove(second.Down))
		applied, err := Migrate(ctx, &opts)
		require.NoError(t, err)
		require.Equal(t, []pgm.MigrationResult{{MigrationName: first.Name, Status: pgm.APPLIED}}, applied)

		opts.MigrationsDir = t.TempDir()
		_, err = genMigration(opts.MigrationsDir, "different", "other")
		require.NoError(t, err)
		_, err = Migrate(ctx, &opts)
		require.ErrorContains(t, err, "migrations are not the same")

		opts.MigrationsDir = t.TempDir()
		opts.Priority = pgm.FS
		reverted, err := Migrate(ctx, &opts)
		require.NoError(t, err)
		require.Equal(t, []pgm.MigrationResult{{MigrationName: first.Name, Status: pgm.REVERTED}}, reverted)
		reverted, err = Migrate(ctx, &opts)
		require.NoError(t, err)
		require.Empty(t, reverted)
	})

	t.Run("should apply 2 migrations", func(t *testing.T) {
		opts := new(pgm.MigratorOptions)
		opts.ConnectionString = connStr
		opts.Command = pgm.MIGRATE
		opts.Priority = pgm.DB
		opts.MigrationsTableSchema = "detmir_jobs"
		opts.MigrationsTable = "migrations"
		opts.MigrationsDir = t.TempDir()

		_, err := genMigration(opts.MigrationsDir, "first_migration", "table1")
		if err != nil {
			t.Fatal(err)
		}

		_, err = genMigration(opts.MigrationsDir, "second_migration", "table2")
		if err != nil {
			t.Fatal(err)
		}

		appliedMigrations1, err := Migrate(ctx, opts)
		assert.Nil(t, err)
		assert.Len(t, appliedMigrations1, 2)
		assert.Contains(t, appliedMigrations1[0].MigrationName, "first_migration")
		assert.Equal(t, pgm.APPLIED, appliedMigrations1[0].Status)
		assert.Contains(t, appliedMigrations1[1].MigrationName, "second_migration")
		assert.Equal(t, pgm.APPLIED, appliedMigrations1[1].Status)

		appliedMigrations2, err := Migrate(ctx, opts)
		if !assert.Nil(t, err) {
			t.FailNow()
		}
		assert.Len(t, appliedMigrations2, 0)

		pool, err := db.Connect(ctx, connStr)
		if !assert.Nil(t, err) {
			t.FailNow()
		}
		defer pool.Close()

		migrationSchemaTables, err := db.Tables(ctx, pool, opts.MigrationsTableSchema)
		if !assert.Nil(t, err) {
			t.FailNow()
		}

		assert.Len(t, migrationSchemaTables, 1)
		assert.Equal(t, opts.MigrationsTableSchema, migrationSchemaTables[0].TableSchema)
		assert.Equal(t, opts.MigrationsTable, migrationSchemaTables[0].TableName)

		testSchemaTables, err := db.Tables(ctx, pool, "test")
		if assert.Nil(t, err) {
			assert.Len(t, testSchemaTables, 2)
			assert.Equal(t, "table1", testSchemaTables[0].TableName)
			assert.Equal(t, "table2", testSchemaTables[1].TableName)
		}

		err = db.ResetForTests(ctx, pool, opts.MigrationsTableNameWithSchema())
		if assert.Nil(t, err) {
			testSchemaTablesAfterReset, err := db.Tables(ctx, pool, "test")
			if assert.Nil(t, err) {
				assert.Len(t, testSchemaTablesAfterReset, 0)
			}
		}
	})

	t.Run("should test fs priority", func(t *testing.T) {
		opts := new(pgm.MigratorOptions)
		opts.ConnectionString = connStr
		opts.Command = pgm.MIGRATE
		opts.Priority = pgm.FS
		opts.MigrationsTableSchema = "detmir_jobs"
		opts.MigrationsTable = "migrations"
		opts.MigrationsDir = t.TempDir()

		_, err := genMigration(opts.MigrationsDir, "first_migration", "table1")
		if !assert.Nil(t, err) {
			t.FailNow()
		}

		migration2, err := genMigration(opts.MigrationsDir, "second_migration", "table2")
		if !assert.Nil(t, err) {
			t.FailNow()
		}

		migration3, err := genMigration(opts.MigrationsDir, "third_migration", "table3")
		if !assert.Nil(t, err) {
			t.FailNow()
		}

		appliedMigrations1, err := Migrate(ctx, opts)
		if !assert.Nil(t, err) {
			t.FailNow()
		}
		assert.Len(t, appliedMigrations1, 3)

		assert.Contains(t, appliedMigrations1[0].MigrationName, "first_migration")
		assert.Equal(t, pgm.APPLIED, appliedMigrations1[0].Status)

		assert.Contains(t, appliedMigrations1[1].MigrationName, "second_migration")
		assert.Equal(t, pgm.APPLIED, appliedMigrations1[1].Status)

		assert.Contains(t, appliedMigrations1[2].MigrationName, "third_migration")
		assert.Equal(t, pgm.APPLIED, appliedMigrations1[2].Status)

		// Удалим 2 и 3 миграцию
		removeErr := errors.Join(
			os.Remove(migration2.Up),
			os.Remove(migration2.Down),
			os.Remove(migration3.Up),
			os.Remove(migration3.Down),
		)

		if !assert.Nil(t, removeErr) {
			t.FailNow()
		}

		// Создадим 4ю миграцю
		_, err = genMigration(opts.MigrationsDir, "fourth_migration", "table4")
		if !assert.Nil(t, err) {
			t.FailNow()
		}

		secondResults, err := Migrate(ctx, opts)
		if !assert.Nil(t, err) {
			t.FailNow()
		}
		assert.Len(t, secondResults, 3)
		assert.Contains(t, secondResults[0].MigrationName, "third")
		assert.Equal(t, pgm.REVERTED, secondResults[0].Status)
		assert.Contains(t, secondResults[1].MigrationName, "second")
		assert.Equal(t, pgm.REVERTED, secondResults[1].Status)
		assert.Contains(t, secondResults[2].MigrationName, "fourth")
		assert.Equal(t, pgm.APPLIED, secondResults[2].Status)

		pool, err := db.Connect(ctx, connStr)
		if !assert.Nil(t, err) {
			t.FailNow()
		}
		defer pool.Close()

		err = db.ResetForTests(ctx, pool, opts.MigrationsTableNameWithSchema())
		if assert.Nil(t, err) {
			testSchemaTablesAfterReset, err := db.Tables(ctx, pool, "test")
			if assert.Nil(t, err) {
				assert.Len(t, testSchemaTablesAfterReset, 0)
			}
		}
	})
}
