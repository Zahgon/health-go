// Package influxdb implements a health check for InfluxDB instance.
package influxdb

import (
	"context"
)

// Config stores InfluxDB API host and possibly parameters.
type Config struct {
	URL string
}

// New returns a check function. It uses InfluxDB health api
// to get status of the instance.
func New(config Config) func(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// since only health api will be used, we don't need to pass
// any Authorization data (token in this case)

// any status different from "pass" is considered as failed
