// Package main is the entry point for the Proxycon CLI application.
// Proxycon is a local proxy server that enables Factory Droid CLI users
// to leverage their Anthropic Max subscription via OAuth authentication.
package main

import (
	"fmt"
	"os"

	"proxycon/internal/cli"
)

// Version information set during build
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	cli.SetVersion(version, commit, date)
	if err := cli.Execute(); err != nil {
		// Print error message if not already printed by command
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
