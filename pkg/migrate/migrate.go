package migrate

import (
	"fmt"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func Run(databaseURL, migrationsPath string) error {
	// golang-migrate pgx driver использует схему "pgx://" вместо "postgres://"
	pgxURL := strings.Replace(databaseURL, "postgres://", "pgx://", 1)
	m, err := migrate.New("file://"+migrationsPath, pgxURL)
	if err != nil {
		return fmt.Errorf("migrate.New: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate.Up: %w", err)
	}

	return nil
}
