package temporal_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/client"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/temporal"
)

func TestIntegrationTemporal(t *testing.T) {
	ctx := context.Background()

	t.Run("default", func(t *testing.T) {
		temporalContainer, err := temporal.Run(ctx, "temporalio/temporal:1.4.1")
		require.NoError(t, err)
		testcontainers.CleanupContainer(t, temporalContainer)

		endpoint, err := temporalContainer.ConnectionString(ctx)
		require.NoError(t, err)

		temporalClient, err := client.Dial(client.Options{
			HostPort: endpoint,
		})
		require.NoError(t, err)
		defer temporalClient.Close()

		// Check if the client can connect to the server
		_, err = temporalClient.CheckHealth(ctx, &client.CheckHealthRequest{})
		require.NoError(t, err)
	})

	t.Run("with persistence", func(t *testing.T) {
		temporalContainer, err := temporal.Run(
			ctx,
			"temporalio/temporal:1.4.1",
			temporal.WithPersistence(true),
		)
		require.NoError(t, err)
		testcontainers.CleanupContainer(t, temporalContainer)

		endpoint, err := temporalContainer.ConnectionString(ctx)
		require.NoError(t, err)

		temporalClient, err := client.Dial(client.Options{
			HostPort: endpoint,
		})
		require.NoError(t, err)
		defer temporalClient.Close()

		// Check if the client can connect to the server
		_, err = temporalClient.CheckHealth(ctx, &client.CheckHealthRequest{})
		require.NoError(t, err)
	})

	t.Run("with custom config and log level", func(t *testing.T) {
		temporalContainer, err := temporal.Run(
			ctx,
			"temporalio/temporal:1.4.1",
			temporal.WithConfig("testdata/custom-config.yaml"),
			temporal.WithLogLevel("debug"),
		)
		require.NoError(t, err)
		testcontainers.CleanupContainer(t, temporalContainer)

		endpoint, err := temporalContainer.ConnectionString(ctx)
		require.NoError(t, err)

		temporalClient, err := client.Dial(client.Options{
			HostPort: endpoint,
		})
		require.NoError(t, err)
		defer temporalClient.Close()

		// Check if the client can connect to the server
		_, err = temporalClient.CheckHealth(ctx, &client.CheckHealthRequest{})
		require.NoError(t, err)
	})
}
