package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func hasSQLState(err error, code string) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pgErr.Code == code
}

func createDatabase(ctx context.Context, cfg *pgx.ConnConfig) error {
	database := cfg.Database
	maintenance := cfg.Copy()
	maintenance.Database = "postgres"
	conn, err := pgx.ConnectConfig(ctx, maintenance)
	if err != nil {
		return fmt.Errorf("connect to maintenance database: %w", err)
	}

	_, err = conn.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{database}.Sanitize())
	// Другой процесс мог создать базу после нашей попытки подключения.
	// Another process may have created the database since the connection attempt.
	if hasSQLState(err, "42P04") {
		err = nil
	}
	return errors.Join(err, conn.Close(ctx))
}

// Подключается к базе и создаёт её, если PostgreSQL сообщает, что она отсутствует.

// Connect opens a pool and creates the database if PostgreSQL reports it missing.
func Connect(ctx context.Context, connectionString string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, connectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	err = pool.Ping(ctx)
	if hasSQLState(err, "3D000") {
		cfg := pool.Config().ConnConfig
		if cfg.Database != "" && cfg.Database != "postgres" {
			if err := createDatabase(ctx, cfg); err != nil {
				pool.Close()
				return nil, fmt.Errorf("create database %q: %w", cfg.Database, err)
			}
			err = pool.Ping(ctx)
		}
	}
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}
	return pool, nil
}
