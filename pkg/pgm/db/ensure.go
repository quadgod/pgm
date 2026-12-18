package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Создаёт схему и таблицу миграций, если они отсутствуют.

// EnsureMigrationsTable creates the schema and migration table if needed.
func EnsureMigrationsTable(
	ctx context.Context,
	conn *pgxpool.Pool,
	migrationsTableSchemaName string,
	migrationsTableName string,
) error {
	_, err := conn.Exec(ctx,
		fmt.Sprintf(`
			CREATE SCHEMA IF NOT EXISTS %s;
			CREATE TABLE IF NOT EXISTS %s.%s (
				migration_name VARCHAR(512) NOT NULL,
				created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP(3),
				down_sql TEXT NOT NULL,
				CONSTRAINT "%s_pk" PRIMARY KEY (migration_name)
			);
		`,
			migrationsTableSchemaName,
			migrationsTableSchemaName,
			migrationsTableName,
			migrationsTableName,
		),
	)

	return err
}
