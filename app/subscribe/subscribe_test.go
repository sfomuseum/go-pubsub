package subscribe

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/sfomuseum/go-pubsub/publisher"
	"github.com/sfomuseum/go-pubsub/subscriber"
)

func TestForwardUntilInputCloses(t *testing.T) {

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	input_ch := make(chan string, 2)
	input_ch <- "first"
	input_ch <- "second"
	close(input_ch)

	sub, err := subscriber.NewChannelSubscriberWithChannel(ctx, input_ch)

	if err != nil {
		t.Fatal(err)
	}

	output_ch := make(chan string, 2)
	pub, err := publisher.NewChannelPublisherWithChannel(ctx, output_ch)

	if err != nil {
		t.Fatal(err)
	}

	logger := slog.Default()
	err = forward(ctx, sub, pub, logger)

	if err != nil {
		t.Fatal(err)
	}

	err = ctx.Err()

	if err != nil {
		t.Fatalf("Forwarding did not finish before the deadline: %v", err)
	}

	if len(output_ch) != 2 {
		t.Fatalf("Expected two messages, got %d", len(output_ch))
	}

	first := <-output_ch
	second := <-output_ch

	if first != "first" || second != "second" {
		t.Fatalf("Unexpected message order: %q, %q", first, second)
	}
}
