package main

import (
	"fmt"
	"os"

	"github.com/golang-migrate/migrate/v4"
	"github.com/hellodhlyn/ato/internal/db/migrations"
)

// MigrateCmd is the command to migrate the database
// example: ato db migrate
type MigrateCmd struct{}

func (c *MigrateCmd) Run() error {
	m, err := migrations.GetMigrations(os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("failed to prepare migration: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}

	fmt.Println("Database migrations completed successfully")
	return nil
}

type DBCmd struct {
	Migrate MigrateCmd `cmd:"" help:"Migrate the database"`
}
