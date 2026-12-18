package fs

import (
	"fmt"
	"os"
	"path"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCreateMigrationIncompletePair(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dir := t.TempDir()
		base := path.Join(dir, fmt.Sprintf("%d_initial", time.Now().UnixMilli()))
		require.NoError(t, os.Mkdir(base+".down.sql", 0o755))

		migration, err := CreateMigration(dir, "initial")
		require.Error(t, err)
		require.Nil(t, migration)
		require.NoFileExists(t, base+".up.sql")

		require.NoError(t, os.WriteFile(base+".up.sql", []byte("SELECT 1;"), 0o600))
		_, err = CreateMigration(dir, "initial")
		require.Error(t, err)
		content, err := os.ReadFile(base + ".up.sql")
		require.NoError(t, err)
		require.Equal(t, "SELECT 1;", string(content))
	})
}

func Test_CreateMigration(t *testing.T) {
	dir := path.Join(t.TempDir(), "migrations")
	require.NoDirExists(t, dir)
	for _, name := range []string{"first_migration", "second_migration"} {
		m, err := CreateMigration(dir, name)
		require.NoError(t, err)
		require.Regexp(t, `^\d+_`+name+`$`, m.Name)
		require.Equal(t, path.Join(dir, m.Name+".up.sql"), m.Up)
		require.Equal(t, path.Join(dir, m.Name+".down.sql"), m.Down)
		require.FileExists(t, m.Up)
		require.FileExists(t, m.Down)
	}
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 4)
}
