package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/madflojo/unfinished/pkg/cli"
)

// Release builds can set this with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	// Let the CLI report a closed output pipe as an output error.
	signal.Ignore(syscall.SIGPIPE)
	cmd := cli.New(cli.Config{
		Version: version,
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
	})

	os.Exit(cmd.Run(os.Args[1:]))
}
