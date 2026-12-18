package fs

import (
	"fmt"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/quadgod/pgm/pkg/pgm"
)

var migrationFilename = regexp.MustCompile(`^[a-zA-Z0-9_.]+$`)

// Объединяет отсортированные SQL-файлы в пары up и down.
// group pairs sorted up and down SQL files.
func group(sortedFiles []string, migDir string) ([]pgm.Migration, error) {
	migrations := make([]pgm.Migration, 0, len(sortedFiles)/2)

	for pair := range slices.Chunk(sortedFiles, 2) {
		if strings.HasSuffix(pair[0], ".up.sql") {
			return nil, fmt.Errorf("not found down migration for \"%s\" migration", pair[0])
		}

		downName, found := strings.CutSuffix(pair[0], ".down.sql")
		if !found {
			return nil, fmt.Errorf("invalid migration filename \"%s\"", pair[0])
		}

		if len(pair) < 2 || pair[1] != downName+".up.sql" {
			return nil, fmt.Errorf("not found up migration for \"%s\" migration", pair[0])
		}

		migrations = append(migrations, pgm.Migration{
			Name: downName,
			Down: path.Join(migDir, pair[0]),
			Up:   path.Join(migDir, pair[1]),
		})
	}

	return migrations, nil
}

// Читает пары файлов миграций в порядке имён.

// ReadMigrationsDir reads migration file pairs in name order.
func ReadMigrationsDir(migDir string) ([]pgm.Migration, error) {
	dirEntries, err := os.ReadDir(migDir)
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("migrations directory does not exist: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read migrations directory %q: %w", migDir, err)
	}

	fNames := make([]string, 0)
	for _, f := range dirEntries {
		if f.IsDir() {
			continue
		}

		if !strings.HasSuffix(f.Name(), ".up.sql") && !strings.HasSuffix(f.Name(), ".down.sql") {
			continue
		}

		if !migrationFilename.MatchString(f.Name()) {
			return nil, fmt.Errorf("invalid migration file name found \"%s\"", f.Name())
		}

		fNames = append(fNames, f.Name())
	}

	// os.ReadDir уже сортирует записи по имени.
	// os.ReadDir already sorts entries by name.
	return group(fNames, migDir)
}
