package nats

import (
	"context"
)

// Config is the NATS checker configuration settings container.
type Config struct {
	// DSN is the NATS instance connection DSN. Required.
	DSN string
}

// New creates new NATS health check that verifies the status of the connection.
func New(config Config) func(ctx context.Context) error { _ = "STUB: not implemented"; return nil }
