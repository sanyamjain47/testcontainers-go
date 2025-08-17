package temporal

import (
	"context"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	// temporalPort is the default port for the Temporal frontend
	temporalPort = "7233/tcp"
	// temporalUIPort is the default port for the Temporal Web UI
	temporalUIPort = "8233/tcp"
)

// TemporalContainer represents the Temporal container type used in the module
type TemporalContainer struct {
	testcontainers.Container
}

// ConnectionString returns the connection string for the Temporal container.
func (c *TemporalContainer) ConnectionString(ctx context.Context) (string, error) {
	return c.PortEndpoint(ctx, temporalPort, "")
}

// UIEndpoint returns the endpoint for the Temporal Web UI.
func (c *TemporalContainer) UIEndpoint(ctx context.Context) (string, error) {
	return c.PortEndpoint(ctx, temporalUIPort, "http")
}

// Run creates an instance of the Temporal container type
func Run(ctx context.Context, img string, opts ...testcontainers.ContainerCustomizer) (*TemporalContainer, error) {
	req := testcontainers.ContainerRequest{
		Image:        img,
		ExposedPorts: []string{temporalPort, temporalUIPort},
		Cmd:          []string{"server", "start-dev", "--ip", "0.0.0.0"},
		WaitingFor:   wait.ForLog("UI:      http://0.0.0.0:8233").WithStartupTimeout(120 * time.Second),
	}

	genericContainerReq := testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	}

	for _, opt := range opts {
		opt.Customize(&genericContainerReq)
	}

	container, err := testcontainers.GenericContainer(ctx, genericContainerReq)
	if err != nil {
		return nil, err
	}

	return &TemporalContainer{Container: container}, nil
}
