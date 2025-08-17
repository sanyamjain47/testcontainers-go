package temporal

import (
	"github.com/testcontainers/testcontainers-go"
)

type options struct {
	YAMLConfig string
	Persistence bool
	LogLevel   string
}

// Option is a function that configures the Temporal container.
type Option func(*options)

// Customize is a NOOP to satisfy the testcontainers.ContainerCustomizer interface.
func (o Option) Customize(*testcontainers.GenericContainerRequest) error {
	// NOOP to satisfy interface.
	return nil
}

// WithConfig sets the YAML configuration for the Temporal server.
func WithConfig(yamlConfig string) Option {
	return func(o *options) {
		o.YAMLConfig = yamlConfig
	}
}

// WithPersistence enables or disables persistence for the Temporal server.
func WithPersistence(enabled bool) Option {
	return func(o *options) {
		o.Persistence = enabled
	}
}

// WithLogLevel sets the log level for the Temporal server.
func WithLogLevel(level string) Option {
	return func(o *options) {
		o.LogLevel = level
	}
}
