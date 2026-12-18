package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Содержит имя таблицы и её схему.

// TableInfo identifies a table by schema and name.
type TableInfo struct {
	TableSchema string
	TableName   string
}

// Возвращает таблицы схемы в порядке имён.

// Tables lists tables in a schema ordered by name.
func Tables(ctx context.Context, pool *pgxpool.Pool, schema string) ([]TableInfo, error) {
	rows, err := pool.Query(
		ctx,
		`SELECT table_schema, table_name FROM information_schema.tables WHERE table_schema = $1 ORDER BY table_name`,
		schema,
	)

	if err != nil {
		return nil, err
	}

	tables, err := pgx.CollectRows(rows, pgx.RowToStructByName[TableInfo])
	if err != nil {
		return nil, fmt.Errorf("collect table names rows error: %w", err)
	}

	return tables, nil
}
