// Package subscribe implements the subscribe command. It forwards messages
// from a subscriber to a publisher in receive order.
package subscribe

import (
	"context"
	"flag"
	"fmt"
	"log/slog"

	"github.com/sfomuseum/go-pubsub/publisher"
	"github.com/sfomuseum/go-pubsub/subscriber"
)

// Run runs the subscribe command using [DefaultFlagSet].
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

// RunWithOptions opens the configured subscriber and publisher and closes
// both before returning. It forwards messages until listening ends or fails.
//
// For Go Cloud subscriptions, a successful publish triggers acknowledgment.
// A publishing error stops forwarding and requests redelivery when supported.
// For other subscribers, publishing errors are logged and forwarding continues.
func RunWithOptions(ctx context.Context, opts *RunOptions, logger *slog.Logger) error {

	sub, err := subscriber.NewSubscriber(ctx, opts.SubscriberURI)

	if err != nil {
		return fmt.Errorf("Failed to create new subscriber, %v", err)
	}

	defer sub.Close()

	pub, err := publisher.NewPublisher(ctx, opts.PublisherURI)

	if err != nil {
		return fmt.Errorf("Failed to create new publisher, %v", err)
	}

	defer pub.Close()

	logger.Info("Listening for messages")

	err = forward(ctx, sub, pub, logger)

	if err != nil {
		return fmt.Errorf("Failed to forward messages, %w", err)
	}

	return nil
}

func forward(ctx context.Context, sub subscriber.Subscriber, pub publisher.Publisher, logger *slog.Logger) error {

	cloud_sub, ok := sub.(*subscriber.GoCloudSubscriber)

	if ok {
		return cloud_sub.ListenFunc(ctx, pub.Publish)
	}

	msg_ch := make(chan string)
	done_ch := make(chan error, 1)

	go func() {
		err := sub.Listen(ctx, msg_ch)
		done_ch <- err
	}()

	for {

		select {
		case err := <-done_ch:
			return err
		case msg, ok := <-msg_ch:

			if !ok {
				err := <-done_ch
				return err
			}

			err := pub.Publish(ctx, msg)

			if err != nil {
				logger.Error("Failed to publish message", "error", err)
			}
		}
	}
}
