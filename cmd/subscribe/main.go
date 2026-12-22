// Command subscribe forwards messages from a source selected by URI.
//
//	subscribe -subscriber-uri URI [-publisher-uri URI]
//
// By default, subscribe writes each message to standard output followed
// by a newline. For example, to print one timestamp per second:
//
//	subscribe -subscriber-uri ticker://
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/sfomuseum/go-pubsub/app/subscribe"
)

func main() {

	ctx := context.Background()
	logger := slog.Default()

	err := subscribe.Run(ctx, logger)

	if err != nil {
		logger.Error("Failed to run subscribe tool", "error", err)
		os.Exit(1)
	}
}
