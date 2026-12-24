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
	os.Exit(cli.RunLocal(os.Args[1:], version, os.Stdout, os.Stderr))
}
