package db

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

func TestHasSQLState(t *testing.T) {
	missing := &pgconn.PgError{Code: "3D000"}
	require.True(t, hasSQLState(fmt.Errorf("connect: %w", missing), "3D000"))
	require.False(t, hasSQLState(&pgconn.PgError{Code: "28P01"}, "3D000"))
	require.False(t, hasSQLState(errors.New("3D000"), "3D000"))
	require.False(t, hasSQLState(nil, "3D000"))
}

func TestConnectInvalidDSN(t *testing.T) {
	pool, err := Connect(t.Context(), "postgres://localhost:invalid/db")
	require.Error(t, err)
	require.Nil(t, pool)
}
