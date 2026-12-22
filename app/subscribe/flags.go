package subscribe

import (
	"flag"

	"github.com/sfomuseum/go-flags/flagset"
)

var subscriber_uri string
var publisher_uri string

// DefaultFlagSet returns a flag set with -subscriber-uri and -publisher-uri
// bound to package variables. Creating a new set resets those variables and
// sets the destination to stdout://?newline=true.
func DefaultFlagSet() *flag.FlagSet {
	fs := flagset.NewFlagSet("subscribe")
	fs.StringVar(&subscriber_uri, "subscriber-uri", "", "A valid sfomuseum/go-pubsub/subscriber.Subscriber URI")
	fs.StringVar(&publisher_uri, "publisher-uri", "stdout://?newline=true", "A valid sfomuseum/go-pubsub/publisher.Publisher URI")
	return fs
}
