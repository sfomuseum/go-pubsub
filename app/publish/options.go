package publish

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"github.com/sfomuseum/go-flags/flagset"
)

// RunOptions configures the destination and input for [RunWithOptions].
type RunOptions struct {
	// PublisherURI selects the destination, for example stdout://?newline=true.
	PublisherURI string
	// Mode selects "stdin" or "readline" for line-oriented input. In
	// "readline" mode a line containing only "." ends input without being
	// published. Any other mode publishes Message once.
	Mode string
	// Message is the payload to send when not reading standard input.
	Message string
}

// OptionsFromFlagSet parses the process arguments using a flag set created
// by [DefaultFlagSet]. PUBSUB_PUBLISHER_URI and PUBSUB_MODE override the
// corresponding flags. In single-message mode, positional arguments are
// joined with spaces to form the message.
func OptionsFromFlagSet(ctx context.Context, fs *flag.FlagSet) (*RunOptions, error) {

	flagset.Parse(fs)

	err := flagset.SetFlagsFromEnvVars(fs, "PUBSUB")

	if err != nil {
		return nil, fmt.Errorf("Failed to derive flags from environment variables, %w", err)
	}

	opts := &RunOptions{
		PublisherURI: publisher_uri,
		Mode:         mode,
	}

	switch mode {
	case "stdin", "readline":
		// pass
	default:
		opts.Message = strings.Join(fs.Args(), " ")
	}

	return opts, nil
}
