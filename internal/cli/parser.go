package cli

import (
	"flag"
	"fmt"
	"os"

	"github.com/onoja123/gomon/internal/config"
)

func ParseArgs() *config.CLIOptions {
	opts := &config.CLIOptions{}

	flag.BoolVar(&opts.Format, "f", false, "Format go files on change")
	flag.BoolVar(&opts.Build, "b", false, "Build package on change")
	flag.BoolVar(&opts.Test, "t", false, "Test package on change")
	flag.BoolVar(&opts.Install, "i", false, "Install package on change")
	flag.BoolVar(&opts.Verbose, "x", false, "Verbose output")
	flag.BoolVar(&opts.NoColors, "no-colors", false, "Disable colored output")
	flag.StringVar(&opts.ConfigPath, "c", "", "Path to config file")
	flag.StringVar(&opts.ConfigPath, "config", "", "Path to config file")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, `gomon - Go source file monitor

Usage:
  gomon [flags] [dir] -- [cmd]

Examples:
  gomon                          # watch current directory and build
  gomon -f                       # watch and format automatically
  gomon -b                       # watch and build automatically
  gomon -t                       # watch and test automatically
  gomon -i                       # watch and install automatically
  gomon -f -b -t -i             # format, build, test and install
  gomon -b path/to/package       # watch directory and build
  gomon -b -x path/to/package    # verbose mode
  gomon src -- go run server.go  # custom command
  gomon -c .gomonrc              # use config file

Flags:
`)
		flag.PrintDefaults()
	}

	flag.Parse()

	args := flag.Args()

	// Parse arguments: [dir] -- [cmd]
	dashIndex := -1
	for i, arg := range args {
		if arg == "--" {
			dashIndex = i
			break
		}
	}

	if dashIndex >= 0 {
		// Has custom command
		if dashIndex > 0 {
			opts.WatchDir = args[0]
		}
		if dashIndex+1 < len(args) {
			opts.Command = args[dashIndex+1:]
		}
	} else if len(args) > 0 {
		// Just directory
		opts.WatchDir = args[0]
	}

	// If no action flags and no custom command, default to build
	if !opts.Format && !opts.Build && !opts.Test && !opts.Install && len(opts.Command) == 0 {
		opts.Build = true
	}

	return opts
}
