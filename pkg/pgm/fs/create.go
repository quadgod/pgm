package fs

import (
	"errors"
	"fmt"
	"os"
	"path"
	"time"

	"github.com/quadgod/pgm/pkg/pgm"
)

func touch(name string) (created bool, err error) {
	file, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if errors.Is(err, os.ErrExist) {
		info, err := os.Lstat(name)
		if err != nil {
			return false, err
		}
		if !info.Mode().IsRegular() {
			return false, fmt.Errorf("migration path is not a regular file: %s", name)
		}
		now := time.Now()
		return false, os.Chtimes(name, now, now)
	}
	if err != nil {
		return false, err
	}
	if err := file.Close(); err != nil {
		return false, errors.Join(err, os.Remove(name))
	}
	return true, nil
}

// Создаёт пару SQL-файлов с общей меткой времени.

// CreateMigration creates up and down SQL files with the same timestamp.
func CreateMigration(migDir, migName string) (*pgm.Migration, error) {
	if err := os.MkdirAll(migDir, 0o755); err != nil {
		return nil, err
	}
	name := fmt.Sprintf("%d_%s", time.Now().UnixMilli(), migName)
	up := path.Join(migDir, name+".up.sql")
	down := path.Join(migDir, name+".down.sql")
	created, err := touch(up)
	if err != nil {
		return nil, err
	}
	if _, err := touch(down); err != nil {
		if created {
			err = errors.Join(err, os.Remove(up))
		}
		return nil, err
	}
	return &pgm.Migration{Name: name, Up: up, Down: down}, nil
}
