package options

import (
	"os"

	"github.com/alecthomas/kingpin/v2"
	"github.com/prometheus/common/promslog/flag"
)

// Init parses flags and environment. version is printed by --version.
func Init(version string) {
	flag.AddFlags(kingpin.CommandLine, PromLogConfig)
	kingpin.Version(version)
	kingpin.CommandLine.UsageWriter(os.Stdout)
	kingpin.HelpFlag.Short('h')
	kingpin.Parse()
}
