package commands

import (
	"context"
	"os"

	"go.laravel.com/console"

	"app/starter"
)

// StarterAdmin creates or updates the initial administrator.
type StarterAdmin struct{}

func (*StarterAdmin) Name() string        { return "starter:admin" }
func (*StarterAdmin) Description() string { return "Create the first administrator from STARTER_ADMIN_* variables" }

func (*StarterAdmin) Run(ctx context.Context, c *console.Console) error {
	name := os.Getenv("STARTER_ADMIN_NAME")
	email := os.Getenv("STARTER_ADMIN_EMAIL")
	password := os.Getenv("STARTER_ADMIN_PASSWORD")
	if err := starter.EnsureAdmin(ctx, name, email, password); err != nil {
		return err
	}
	c.Line("Administrator ready: " + email)
	return nil
}
