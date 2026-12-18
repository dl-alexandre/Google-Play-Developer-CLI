// Package cli provides the Kong-based CLI framework for gpd.
package cli

import (
	"context"
	stderrors "errors"
	"fmt"
	"os"
	"path/filepath"
	"text/tabwriter"
	"time"

	"github.com/alecthomas/kong"
	"github.com/dl-alexandre/Google-Play-Developer-CLI/internal/cache"
	"github.com/dl-alexandre/Google-Play-Developer-CLI/internal/cli/outfmt"
	"github.com/dl-alexandre/Google-Play-Developer-CLI/internal/config"
	"github.com/dl-alexandre/Google-Play-Developer-CLI/internal/errors"
	"github.com/dl-alexandre/Google-Play-Developer-CLI/internal/extensions"
	fleetcmd "github.com/dl-alexandre/Google-Play-Developer-CLI/internal/fleetcmd"
	"github.com/dl-alexandre/Google-Play-Developer-CLI/internal/logging"
)

// Globals contains all global flags shared across all commands.
type Globals struct {
	Package     string        `help:"App package name" short:"p"`
	Output      string        `help:"Output format: json, table, markdown, csv, excel (default: table on TTY, json in pipes/CI; override with GPD_DEFAULT_OUTPUT)" default:"json" enum:"json,table,markdown,csv,excel"`
	Pretty      bool          `help:"Pretty print JSON output"`
	Timeout     time.Duration `help:"Network timeout" default:"30s"`
	StoreTokens string        `help:"Token storage: auto, never, secure" default:"auto" enum:"auto,never,secure"`
	Fields      string        `help:"JSON field projection (comma-separated paths)"`
	Quiet       bool          `help:"Suppress non-error output"`
	Verbose     bool          `help:"Enable verbose logging" short:"v"`
	KeyPath     string        `help:"Path to service account key file"`
	Profile     string        `help:"Configuration profile to use"`
	CacheDir    string        `help:"Cache directory for temporary data" env:"GPD_CACHE_DIR"`

	// Context is set by RunKongCLI and propagated to commands
	Context context.Context `kong:"-"`

	// Cache is initialized by RunKongCLI
	Cache *cache.Cache `kong:"-"`
}

// KongCLI represents the complete Kong CLI structure.
type KongCLI struct {
	Globals

	// Top-level commands
	Auth          AuthCmd          `cmd:"" help:"Authentication commands"`
	Config        ConfigCmd        `cmd:"" help:"Configuration commands"`
	Publish       PublishCmd       `cmd:"" help:"Publishing commands"`
	Reviews       ReviewsCmd       `cmd:"" help:"Review management commands"`
	Vitals        VitalsCmd        `cmd:"" help:"Android vitals commands"`
	Monitor       MonitorCmd       `cmd:"" help:"Monitoring and alerting commands"`
	Analytics     AnalyticsCmd     `cmd:"" help:"Analytics commands"`
	Purchases     PurchasesCmd     `cmd:"" help:"Purchase verification commands"`
	Monetization  MonetizationCmd  `cmd:"" help:"Monetization commands"`
	Permissions   PermissionsCmd   `cmd:"" help:"Permissions management"`
	Recovery      RecoveryCmd      `cmd:"" help:"App recovery commands"`
	Apps          AppsCmd          `cmd:"" help:"App discovery commands"`
	Games         GamesCmd         `cmd:"" help:"Google Play Games services"`
	Integrity     IntegrityCmd     `cmd:"" help:"Play Integrity API commands"`
	Migrate       MigrateCmd       `cmd:"" help:"Migration commands"`
	CustomApp     CustomAppCmd     `cmd:"" help:"Custom app publishing" aliases:"customapp"`
	GeneratedApks GeneratedApksCmd `cmd:"" help:"Generated APKs management"`
	SystemApks    SystemApksCmd    `cmd:"" help:"System APKs management"`
	Grouping      GroupingCmd      `cmd:"" help:"App access grouping"`
	Version       VersionCmd       `cmd:"" help:"Show version information"`
	CheckUpdate   UpdateCheckCmd   `cmd:"" name:"check-update" help:"Check for available updates"`
	Completion    CompletionCmd    `cmd:"" help:"Generate shell completion scripts"`
	Maintenance   MaintenanceCmd   `cmd:"" help:"System maintenance and monitoring commands"`

	// New advanced commands
	Bulk        BulkCmd        `cmd:"" help:"Batch operations for uploads and updates"`
	Compare     CompareCmd     `cmd:"" help:"Compare metrics across multiple apps"`
	ReleaseMgmt ReleaseMgmtCmd `cmd:"" name:"release-mgmt" help:"Advanced release management"`
	Testing     TestingCmd     `cmd:"" help:"Testing and QA tools"`
	Automation  AutomationCmd  `cmd:"" help:"CI/CD release automation"`
	Workflow    WorkflowCmd    `cmd:"" help:"Declarative workflow execution"`

	// High-level operator commands (ASC-style job ergonomics)
	Validate ValidateCmd `cmd:"" help:"Submission readiness / pre-publish validation report"`

	// Extension commands
	Extension ExtensionCmd `cmd:"" help:"Manage CLI extensions"`

	// Help is automatically provided by Kong
}

// Run executes the Kong CLI and returns the exit code.
func RunKongCLI() int {
	// Check if first argument is an extension to run
	// This must happen before Kong parsing. If an extension is found,
	// tryRunExtension does not return (the process exits).
	tryRunExtension(os.Args[1:])

	var cli KongCLI

	// Set default cache directory
	if cli.CacheDir == "" {
		homeDir, err := os.UserHomeDir()
		if err == nil {
			cli.CacheDir = filepath.Join(homeDir, ".gpd", "cache")
		}
	}

	// Initialize cache
	if cli.CacheDir != "" {
		cli.Cache = cache.New(cli.CacheDir, 24*time.Hour)
	}

	// Perform automatic update check (non-blocking)
	AutoUpdateCheck(cli.CacheDir)

	parser, err := kong.New(&cli,
		kong.Name("gpd"),
		kong.Description("Google Play Developer CLI - A fast, lightweight command-line interface for the Google Play Developer Console."),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{
			Compact: true,
			Summary: true,
		}),
		kong.Help(buildHelpWithExtensions),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating parser: %v\n", err)
		return errors.ExitGeneralError
	}

	kongCtx, err := parser.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return errors.ExitValidationError
	}

	// Resolve auth profile once for all commands:
	// --profile > GPD_AUTH_PROFILE > config activeProfile > "default"
	cli.Profile = config.ResolveAuthProfile(cli.Profile)
	// TTY-aware output: explicit --output > GPD_DEFAULT_OUTPUT > table(TTY)/json(pipe)
	cli.Output = outfmt.ResolveOutputFromEnvAndTTY(cli.Output, os.Args[1:])
	applyAuthGlobals(&cli.Globals)

	// Set up verbose logging if requested
	if cli.Verbose {
		logger := logging.NewLogger(os.Stderr, true)
		logger.SetLevel(logging.LevelDebug)
		logging.SetDefault(logger)
		logging.Debug("Verbose logging enabled")
	}

	// Create context with timeout from globals
	ctx, cancel := context.WithTimeout(context.Background(), cli.Timeout)
	defer cancel()
	cli.Context = ctx

	logging.Debug("Command execution started",
		logging.String("timeout", cli.Timeout.String()),
		logging.String("profile", cli.Profile),
	)

	// Execute the selected command
	err = kongCtx.Run(&cli.Globals)
	if err != nil {
		var apiErr *errors.APIError
		if stderrors.As(err, &apiErr) {
			// Print the error before exiting: without this an APIError exits
			// with only a status code and no message (a silent failure).
			fleetcmd.Report(apiErr, cli.Output == "json")
			return apiErr.ExitCode()
		}
		fleetcmd.Report(err, cli.Output == "json")
		return errors.ExitGeneralError
	}

	return errors.ExitSuccess
}

// buildHelpWithExtensions creates a custom help function that includes installed extensions.
func buildHelpWithExtensions(options kong.HelpOptions, ctx *kong.Context) error {
	// First, print the standard help
	if err := kong.DefaultHelpPrinter(options, ctx); err != nil {
		return err
	}

	// Query installed extensions
	extList, err := extensions.List()
	if err != nil {
		// Silently skip if we can't list extensions
		return nil
	}

	// If no extensions installed, just return
	if len(extList) == 0 {
		return nil
	}

	// Build and print extension commands section
	_, _ = fmt.Fprintln(ctx.Stdout)
	_, _ = fmt.Fprintln(ctx.Stdout, "Extension Commands:")

	w := tabwriter.NewWriter(ctx.Stdout, 0, 0, 2, ' ', 0)
	for _, ext := range extList {
		desc := ext.Description
		if len(desc) > 50 {
			desc = desc[:47] + "..."
		}
		if desc == "" {
			desc = "Extension command"
		}
		_, _ = fmt.Fprintf(w, "  gpd %s\t%s\n", ext.Name, desc)
	}
	_ = w.Flush()

	return nil
}
