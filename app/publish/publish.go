// Package publish implements the publish command. It sends a single message
// or reads messages line by line from standard input.
package publish

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/sfomuseum/go-pubsub/publisher"
)

// Run runs the publish command using [DefaultFlagSet].
func Run(ctx context.Context, logger *slog.Logger) error {
	fs := DefaultFlagSet()
	return RunWithFlagSet(ctx, fs, logger)
}

// RunWithFlagSet parses the command line and environment using
// [OptionsFromFlagSet], then calls [RunWithOptions].
func RunWithFlagSet(ctx context.Context, fs *flag.FlagSet, logger *slog.Logger) error {

	opts, err := OptionsFromFlagSet(ctx, fs)

	if err != nil {
		return fmt.Errorf("Failed to derive options from flagset, %w", err)
	}

	return RunWithOptions(ctx, opts, logger)
}

// RunWithOptions opens the configured publisher, sends messages according
// to opts.Mode and closes the publisher before returning. It stops at the
// first error opening the publisher, reading input or publishing a message.
func RunWithOptions(ctx context.Context, opts *RunOptions, logger *slog.Logger) error {

	pub, err := publisher.NewPublisher(ctx, opts.PublisherURI)

	if err != nil {
		return fmt.Errorf("Failed to create new publisher, %v", err)
	}

	defer pub.Close()

	switch opts.Mode {
	case "stdin", "readline":

		interactive := opts.Mode == "readline"

		if interactive {
			logger.Info("Type messages to publish")
		}

		return publishLines(ctx, pub, os.Stdin, interactive)

	default:

		err := pub.Publish(ctx, opts.Message)

		if err != nil {
			return fmt.Errorf("Failed to publish message, %w", err)
		}
	}

	return nil
}

func publishLines(ctx context.Context, pub publisher.Publisher, input io.Reader, interactive bool) error {

	scanner := bufio.NewScanner(input)

	for scanner.Scan() {

		line := scanner.Text()

		if interactive && line == "." {
			break
		}

		err := pub.Publish(ctx, line)

		if err != nil {
			return fmt.Errorf("Failed to publish message, %w", err)
		}
	}

	err := scanner.Err()

	if err != nil {
		return fmt.Errorf("Failed to scan input, %w", err)
	}

	return nil
}
