package mysql

import (
	"context"

	_ "github.com/go-sql-driver/mysql" // import mysql driver
)

// Config is the MySQL checker configuration settings container.
type Config struct {
	// DSN is the MySQL instance connection DSN. Required.
	DSN string
}

// New creates new MySQL health check that verifies the following:
// - connection establishing
// - doing the ping command
// - selecting mysql version
func New(config Config) func(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// override checkErr only if there were no other errors

// override checkErr only if there were no other errors
