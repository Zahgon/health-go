package postgres

import (
	"context"

	_ "github.com/lib/pq" // import pg driver
)

// Config is the PostgreSQL checker configuration settings container.
type Config struct {
	// DSN is the PostgreSQL instance connection DSN. Required.
	DSN string
}

// New creates new PostgreSQL health check that verifies the following:
// - connection establishing
// - doing the ping command
// - selecting postgres version
func New(config Config) func(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// override checkErr only if there were no other errors

// override checkErr only if there were no other errors
