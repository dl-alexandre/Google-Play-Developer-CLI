package cli

import (
	fleetcmd "github.com/dl-alexandre/Google-Play-Developer-CLI/internal/fleetcmd"
	"github.com/dl-alexandre/cli-tools/update"
	"github.com/dl-alexandre/cli-tools/version"
)

// UpdateCheckCmd wraps the shared cli-tools update checker.
type UpdateCheckCmd struct {
	Force  bool   `help:"Force check, bypassing cache" flag:"force"`
	Format string `help:"Output format" enum:"json,table" default:"table"`
}

// UpdateInfo is re-exported for compatibility with callers of the CLI package.
type UpdateInfo = update.Info

func updateChecker(cacheDir string) *update.Checker {
	return update.New(update.Config{
		CurrentVersion: version.Version,
		BinaryName:     version.BinaryName,
		GitHubRepo:     GitHubRepo,
		CacheDir:       cacheDir,
		InstallCommand: "brew upgrade gpd",
	})
}

// Run executes the update check.
func (c *UpdateCheckCmd) Run(globals *Globals) error {
	checker := updateChecker(globals.CacheDir)
	info, err := checker.Check(c.Force)
	if err != nil {
		return err
	}
	return update.DisplayUpdate(info, version.BinaryName, c.Format, checker.Config.InstallCommand)
}

// AutoUpdateCheck starts the shared non-blocking update check.
func AutoUpdateCheck(cacheDir string) {
	if !fleetcmd.AllowNotice() {
		return
	}

	updateChecker(cacheDir).AutoCheck()
}
