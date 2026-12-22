// Command publish sends messages to a destination selected by URI.
//
//	publish -publisher-uri URI [message ...]
//	publish -publisher-uri URI -mode stdin
//	publish -publisher-uri URI -mode readline
//
// By default, publish joins the message arguments with spaces and sends
// one message. Both input modes send one message per line until EOF.
// In readline mode, a line containing only "." also ends input.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/sfomuseum/go-pubsub/app/publish"
)

func main() {

	ctx := context.Background()
	logger := slog.Default()

	err := publish.Run(ctx, logger)

	if err != nil {
		logger.Error("Failed to run publish tool", "error", err)
		os.Exit(1)
	}
}
