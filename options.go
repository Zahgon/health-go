package health

import (
	"go.opentelemetry.io/otel/trace"
)

// Option is the health-container options type
type Option func(*Health) error

// WithChecks adds checks to newly instantiated health-container
func WithChecks(checks ...Config) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithTracerProvider sets trace provider for the checks and instrumentation name that will be used
// for tracer from trace provider.
func WithTracerProvider(tp trace.TracerProvider, instrumentationName string) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithComponent sets the component description of the component to which this check refer
func WithComponent(component Component) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithMaxConcurrent sets max number of concurrently running checks.
// Set to 1 if want to run all checks sequentially.
func WithMaxConcurrent(n int) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithSystemInfo enables the option to return system information about the go process.
func WithSystemInfo() Option { _ = "STUB: not implemented"; return *new(Option) }
