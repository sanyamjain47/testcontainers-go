package temporal

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
)

func TestOptions(t *testing.T) {
	t.Run("WithConfig", func(t *testing.T) {
		opt := WithConfig("my-config")
		settings := &options{}
		opt(settings)
		assert.Equal(t, "my-config", settings.YAMLConfig)
	})

	t.Run("WithPersistence", func(t *testing.T) {
		opt := WithPersistence(true)
		settings := &options{}
		opt(settings)
		assert.True(t, settings.Persistence)
	})

	t.Run("WithLogLevel", func(t *testing.T) {
		opt := WithLogLevel("debug")
		settings := &options{}
		opt(settings)
		assert.Equal(t, "debug", settings.LogLevel)
	})
}

func TestCustomize(t *testing.T) {
	opt := Option(func(o *options) {})
	req := &testcontainers.GenericContainerRequest{}
	err := opt.Customize(req)
	assert.NoError(t, err)
}
