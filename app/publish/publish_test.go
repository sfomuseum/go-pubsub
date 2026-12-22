package publish

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/sfomuseum/go-pubsub/publisher"
)

func TestPublishLines(t *testing.T) {

	ctx := t.Context()

	tests := []struct {
		interactive bool
		expected    []string
	}{
		{
			interactive: true,
			expected:    []string{"two words"},
		},
		{
			interactive: false,
			expected:    []string{"two words", ".", "last"},
		},
	}

	for _, test := range tests {

		msg_ch := make(chan string, 3)
		pub, err := publisher.NewChannelPublisherWithChannel(ctx, msg_ch)

		if err != nil {
			t.Fatal(err)
		}

		input := strings.NewReader("two words\n.\nlast")
		err = publishLines(ctx, pub, input, test.interactive)

		if err != nil {
			t.Fatal(err)
		}

		close(msg_ch)

		var messages []string

		for msg := range msg_ch {
			messages = append(messages, msg)
		}

		if !slices.Equal(messages, test.expected) {
			t.Fatalf("got %q, want %q", messages, test.expected)
		}
	}
}

func TestPublishLinesCanceledSend(t *testing.T) {

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	msg_ch := make(chan string)
	pub, err := publisher.NewChannelPublisherWithChannel(ctx, msg_ch)

	if err != nil {
		t.Fatal(err)
	}

	input := strings.NewReader("message")
	err = publishLines(ctx, pub, input, false)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
