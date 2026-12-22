package subscribe

import (
	"context"
	"flag"
	"fmt"

	"github.com/sfomuseum/go-flags/flagset"
)

// RunOptions configures the source and destination for [RunWithOptions].
type RunOptions struct {
	// SubscriberURI selects the message source, for example ticker://.
	SubscriberURI string
	// PublisherURI selects the destination for each received message.
	PublisherURI string
}

// OptionsFromFlagSet parses the process arguments using a flag set created
// by [DefaultFlagSet]. PUBSUB_SUBSCRIBER_URI and PUBSUB_PUBLISHER_URI
// override the corresponding flags.
func OptionsFromFlagSet(ctx context.Context, fs *flag.FlagSet) (*RunOptions, error) {

	flagset.Parse(fs)

	err := flagset.SetFlagsFromEnvVars(fs, "PUBSUB")

	if err != nil {
		return nil, fmt.Errorf("Failed to derive flags from environment variables, %w", err)
	}

	opts := &RunOptions{
		SubscriberURI: subscriber_uri,
		PublisherURI:  publisher_uri,
	}

	return opts, nil
}
