package main

import (
	"context"
	"fmt"
	"os"

	"github.com/hellodhlyn/ato/internal/db"
	"github.com/hellodhlyn/ato/internal/servers/authenticators"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CredentialsCmd struct {
	Generate GenerateCmd `cmd:"" help:"Generate a new API key"`
}

type GenerateCmd struct {
	Scopes []string `flag:"scopes" help:"Scopes of the API key" required:"true"`
}

func (c *GenerateCmd) Run() error {
	pool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()

	token, err := authenticators.GenerateAPICredential(context.Background(), db.New(pool), c.Scopes)
	if err != nil {
		return err
	}

	fmt.Printf("Generated API key: %s\n\nYou can't see it again! Please save it in a secure location.\n", token)
	return nil
}
