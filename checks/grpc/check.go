package grpc

import (
	"context"
	"time"

	"google.golang.org/grpc"
)

const defaultCheckTimeout = 5 * time.Second

// Config is the gRPC checker configuration settings container.
type Config struct {
	// Target is the address of the gRPC server
	Target string
	// Service is the name of the gRPC service
	Service string
	// DialOptions configure how we set up the connection
	DialOptions []grpc.DialOption
	// CheckTimeout is the duration that health check will try to get gRPC service health status.
	// If not set - 5 seconds
	CheckTimeout time.Duration
}

// New creates new gRPC health check
func New(config Config) func(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// Set up a connection to the gRPC server
