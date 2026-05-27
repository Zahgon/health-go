package cassandra

import (
	"context"

	"github.com/gocql/gocql"
)

// Config is the Cassandra checker configuration settings container.
type Config struct {
	// Hosts is a list of Cassandra hosts. Optional if Session is supplied.
	Hosts []string
	// Keyspace is the Cassandra keyspace to which you want to connect. Optional if Session is supplied.
	Keyspace string
	// Session is a gocql session and can be used in place of Hosts and Keyspace. Recommended.
	// Optional if Hosts & Keyspace are supplied.
	Session *gocql.Session
}

// New creates new Cassandra health check that verifies that a connection exists and can be used to query the cluster.
func New(config Config) func(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func initSession(c Config) (func(), *gocql.Session, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}
