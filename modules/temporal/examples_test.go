package temporal_test

import (
	"context"
	"fmt"
	"log"

	"github.com/sirupsen/logrus"
	"github.com/testcontainers/testcontainers-go/modules/temporal"
	"go.temporal.io/sdk/client"
	logrusadapter "logur.dev/adapter/logrus"
	"logur.dev/logur"
)

func ExampleRun() {
	// runTemporalContainer {
	ctx := context.Background()

	// Create logrus logger
	logrusLogger := logrus.New()
	logrusLogger.SetLevel(logrus.InfoLevel)

	// Adapt it for Temporal
	logger := logur.LoggerToKV(logrusadapter.New(logrusLogger))

	temporalContainer, err := temporal.Run(ctx, "temporalio/temporal:1.4.1")
	if err != nil {
		log.Fatalf("failed to start container: %s", err)
	}
	defer func() {
		if err := temporalContainer.Terminate(ctx); err != nil {
			log.Fatalf("failed to terminate container: %s", err)
		}
	}()
	// }

	endpoint, err := temporalContainer.ConnectionString(ctx)
	if err != nil {
		log.Fatalf("failed to get connection string: %s", err)
	}

	temporalClient, err := client.Dial(client.Options{
		HostPort: endpoint,
		Logger:   logger,
	})
	if err != nil {
		log.Fatalf("failed to dial temporal: %s", err)
	}
	defer temporalClient.Close()

	_, err = temporalClient.CheckHealth(ctx, &client.CheckHealthRequest{})
	if err != nil {
		log.Fatalf("failed to check health: %s", err)
	}

	fmt.Println("Successfully connected to Temporal!")

	// Output:
	// Successfully connected to Temporal!
}
