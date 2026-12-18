// Package main provides the entry point for the gpd CLI.
package main

import (
	"os"

	"github.com/dl-alexandre/Google-Play-Developer-CLI/internal/cli"
	fleetcmd "github.com/dl-alexandre/Google-Play-Developer-CLI/internal/fleetcmd"
	cliver "github.com/dl-alexandre/cli-tools/version"
)

func main() {
	(fleetcmd.Config{
		Name: "gpd", Version: cliver.Version, Repository: "dl-alexandre/Google-Play-Developer-CLI",
		Model:       func() any { return &cli.KongCLI{} },
		Credentials: [][]string{{"GPD_SERVICE_ACCOUNT_KEY"}},
	}).Start()

	os.Exit(run())
}

func run() int {
	// Use Kong-based CLI
	return cli.RunKongCLI()
}
