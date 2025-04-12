package main

import (
	"fmt"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

// MigrateCmd is the command to migrate the database
// example: ato db migrate
type MigrateCmd struct{}

func (c *MigrateCmd) Run() error {
	dbURL := os.Getenv("DATABASE_URL")
	migrationsPath := "file://configs/db/migrations"
	m, err := migrate.New(migrationsPath, dbURL)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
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
