package cfg

import (
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/spf13/pflag"
)

const (
	// CfgFile
	CfgFile = "config.file"
	// CfgSave triggers periodic config saves
	CfgSave = "config.save"

	// LogLevel error warn info debug
	LogLevel = "log.level"
	// LogSource should we log the source
	LogSource = "log.source"
	// LogJson log in json
	LogJson = "log.json"

	// NatsURL The URL NATS can be accessed
	NatsURL = "nats.url"

	// NatsStreamTimeout Timeout after which a bulk send is considered completed
	NatsStreamTimeout = "nats.stream.timeout"

	// JetstreamName the name of the jetstream
	JetstreamName = "jetstream.name"
	// JetstreamName the name of the jetstream key/value store
	JetstreamKvName = "jetstream.kv_name"
	// JetstreamSubjects Subjects to be stored in jetstream
	JetstreamSubjects = "jetstream.subjects"
)

var (
	// DefaultConfluenceMaxAge is the max age of a confluence page to be included
	DefaultConfluenceMaxAge = 7 * 365 * 24 * time.Hour
)

func init() {
	pflag.Bool(CfgSave, false, "Should the configs be written to file periodically")
	pflag.String(CfgFile, fmt.Sprintf("%s.yml", appName), "File with the config to load")
	pflag.String(LogLevel, "warn", "Set the loglevel: error warn info debug trace off")
	pflag.Bool(LogSource, false, "Log the source line")
	pflag.Bool(LogJson, false, "Log in json")

	pflag.String(NatsURL, nats.DefaultURL, "The URL NATS can be accessed")
	pflag.Duration(NatsStreamTimeout, time.Minute, "Timeout after which a bulk send is considered completed")
	pflag.String(JetstreamName, "OIM", "the name of the jetstream")
	pflag.String(JetstreamKvName, "OIM-config", "the name of the jetstream key/value store")
	pflag.StringSlice(JetstreamSubjects, []string{"oim.>"}, "Subjects to be stored in jetstream")
}
