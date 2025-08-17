# Temporal Testcontainer

This module provides a Testcontainers implementation for Temporal.

## Usage

The Temporal CLI provides direct access to a Temporal Service via the terminal. It's a powerful tool for managing, monitoring, and debugging Temporal Applications. You can use it to start, stop, inspect and operate on Workflows and Activities, and perform administrative tasks such as Namespace, Schedule, and Task Queue management.

The Temporal CLI also includes an embedded Temporal Service suitable for use in development and CI/CD. It includes the Temporal Server⁠, SQLite persistence, and the Temporal Web UI⁠.

See full documentation at https://docs.temporal.io/cli⁠

### Running the container

The CLI is set as the container's entry point. It can be run as follows:

```go
package temporal_test

import (
	"context"
	"fmt"
	"log"

	"go.temporal.io/sdk/client"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/temporal"
)

func ExampleRun() {
	// runTemporalContainer {
	ctx := context.Background()

	temporalContainer, err := temporal.Run(ctx, "temporalio/temporal:latest")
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
```

Note that for dev server to be accessible from host system, it needs to listen on external IP and the ports need to be forwarded. The testcontainer will expose the ports `7233` and `8233`.
