package migrations

import (
	"embed"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed sql/*.sql
var migrationsFS embed.FS

func GetMigrations(dbURL string) (*migrate.Migrate, error) {
	migrationDir, err := iofs.New(migrationsFS, "sql")
	if err != nil {
		return nil, err
	}

	m, err := migrate.NewWithSourceInstance("iofs", migrationDir, dbURL)
	if err != nil {
		return nil, err
	}
	return m, nil
}
