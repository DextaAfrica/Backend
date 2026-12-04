package db

import (
	"errors"
	"fmt"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

// Migrate applies every pending SQL migration in migrationsPath. It is safe
// to call on every boot: golang-migrate no-ops when the schema is already
// current. Controlled by DATABASE_AUTO_MIGRATE so a production deployment
// can instead run migrations as an explicit release step if preferred.
func Migrate(databaseURL, migrationsPath string) error {
	if !strings.Contains(migrationsPath, "://") {
		migrationsPath = "file://" + migrationsPath
	}
	m, err := migrate.New(migrationsPath, databaseURL)
	if err != nil {
		return fmt.Errorf("db: init migrator: %w", err)
	}
	defer m.Close()

	// If the database previously tracked higher incremental migration versions
	// (e.g. version 2..7 before schema consolidation) or was left dirty, reset
	// the migration pointer so the consolidated idempotent 000001 schema can
	// reconcile cleanly without "no migration found for version N" errors.
	if version, dirty, vErr := m.Version(); vErr == nil && (version > 1 || dirty) {
		if fErr := m.Force(-1); fErr != nil {
			return fmt.Errorf("db: reset consolidated migration version %d: %w", version, fErr)
		}
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("db: apply migrations: %w", err)
	}
	return nil
}
