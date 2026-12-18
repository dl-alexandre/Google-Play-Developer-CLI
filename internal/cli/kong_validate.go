package cli

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/dl-alexandre/Google-Play-Developer-CLI/internal/api"
	"github.com/dl-alexandre/Google-Play-Developer-CLI/internal/errors"
	"github.com/dl-alexandre/Google-Play-Developer-CLI/internal/output"
)

// ValidateCmd is a high-level readiness report (ASC `validate` analogue).
// It composes local checks and an optional dry-run plan for publish steps.
// Network calls are skipped by default for safe CI preflight; pass --network
// to run an opt-in package access probe (requires --package and credentials).
type ValidateCmd struct {
	Track   string `help:"Target track for the readiness plan" default:"internal" enum:"internal,alpha,beta,production"`
	File    string `help:"Optional APK/AAB path to validate locally" type:"existingfile"`
	Strict  bool   `help:"Treat warnings as failures"`
	DryRun  bool   `help:"Plan checks without network side effects (default true)" default:"true"`
	Network bool   `help:"Opt-in network probes: package access, track list, listing (requires --package and credentials)"`
}

// validatePackageAccessProbe is the network probe used by validate --network.
// Defaults to probePackageAccess; tests may override.
var validatePackageAccessProbe = defaultValidatePackageAccessProbe

// validateTrackProbe lists tracks for a package (injectable for tests).
var validateTrackProbe = defaultValidateTrackProbe

// validateListingProbe checks default listing presence (injectable for tests).
var validateListingProbe = defaultValidateListingProbe

type readinessCheck struct {
	Name           string `json:"name"`
	Status         string `json:"status"` // pass, fail, warn, skip
	Message        string `json:"message"`
	Recommendation string `json:"recommendation,omitempty"`
}

// Run executes the validate command.
func (cmd *ValidateCmd) Run(globals *Globals) error {
	pkg := strings.TrimSpace(globals.Package)
	checks := make([]readinessCheck, 0, 8)

	// Package required for a real readiness report.
	if pkg == "" {
		checks = append(checks, readinessCheck{
			Name:    "package",
			Status:  "fail",
			Message: "package name is required (--package)",
		})
	} else {
		checks = append(checks, readinessCheck{
			Name:    "package",
			Status:  "pass",
			Message: fmt.Sprintf("package=%s", pkg),
		})
		if !validAndroidPackageName(pkg) {
			checks = append(checks, readinessCheck{
				Name:           "package.format",
				Status:         "fail",
				Message:        fmt.Sprintf("%q is not a valid Android application ID", pkg),
				Recommendation: "Use a dotted package name with at least two non-empty identifier segments",
			})
		} else {
			checks = append(checks, readinessCheck{
				Name:    "package.format",
				Status:  "pass",
				Message: "package name format is valid",
			})
		}
	}

	// Track validity
	if !api.IsValidTrack(cmd.Track) {
		checks = append(checks, readinessCheck{
			Name:    "track",
			Status:  "fail",
			Message: fmt.Sprintf("invalid track %q", cmd.Track),
		})
	} else {
		checks = append(checks, readinessCheck{
			Name:    "track",
			Status:  "pass",
			Message: fmt.Sprintf("track=%s", cmd.Track),
		})
	}

	// Optional artifact checks
	if strings.TrimSpace(cmd.File) != "" {
		checks = append(checks, validateArtifactFile(cmd.File)...)
	} else {
		checks = append(checks, readinessCheck{
			Name:           "artifact",
			Status:         "warn",
			Message:        "no --file provided; artifact checks were not run",
			Recommendation: "Pass --file with the APK or AAB you plan to publish for local archive checks",
		})
	}

	// Profile / output contract notes (local)
	profile := strings.TrimSpace(globals.Profile)
	if profile == "" {
		profile = "default"
	}
	checks = append(checks, readinessCheck{
		Name:    "profile",
		Status:  "pass",
		Message: fmt.Sprintf("auth profile=%s", profile),
	})
	checks = append(checks, readinessCheck{
		Name:    "output",
		Status:  "pass",
		Message: fmt.Sprintf("output=%s", globals.Output),
	})

	// Opt-in network probes. Default remains local-safe for CI without credentials.
	checks = append(checks, cmd.runNetworkPackageAccessCheck(globals, pkg))
	checks = append(checks, cmd.runNetworkTrackCheck(globals, pkg))
	checks = append(checks, cmd.runNetworkListingCheck(globals, pkg))

	// Planned publish steps (informational; no side effects from the plan itself)
	plan := []string{
		fmt.Sprintf("publish upload --package %s --track %s", pkgOrPlaceholder(pkg), cmd.Track),
		fmt.Sprintf("publish status --package %s --track %s", pkgOrPlaceholder(pkg), cmd.Track),
	}

	passed, failed, warnings, skipped := 0, 0, 0, 0
	for _, c := range checks {
		switch c.Status {
		case "pass":
			passed++
		case "fail":
			failed++
		case "warn":
			warnings++
		default:
			skipped++
		}
	}

	status := "ready"
	if failed > 0 {
		status = "not_ready"
	} else if warnings > 0 && cmd.Strict {
		status = "not_ready"
	} else if warnings > 0 {
		status = "ready_with_warnings"
	}

	data := map[string]interface{}{
		"status":   status,
		"package":  pkg,
		"track":    cmd.Track,
		"dryRun":   cmd.DryRun,
		"network":  cmd.Network,
		"strict":   cmd.Strict,
		"checks":   checks,
		"passed":   passed,
		"failed":   failed,
		"warnings": warnings,
		"skipped":  skipped,
		"plan":     plan,
		"next": []string{
			"gpd auth check --package <pkg>",
			"gpd validate --package <pkg> --network",
			"gpd publish play <app.aab> --package <pkg> --track <track> --dry-run",
			"gpd publish play <app.aab> --package <pkg> --track <track>",
		},
	}

	result := output.NewResult(data).WithServices("validate")
	// No-op only when no network side effects occurred.
	if cmd.DryRun && !cmd.Network {
		result = result.WithNoOp("dry-run mode")
	}

	if err := outputResult(result, globals.Output, globals.Pretty); err != nil {
		return err
	}

	if status == "not_ready" {
		return errors.NewAPIError(errors.CodeValidationError, "readiness validation failed").
			WithHint("Fix failing checks in the validate report").
			WithDetails(map[string]interface{}{"failed": failed, "warnings": warnings})
	}
	return nil
}

// runNetworkPackageAccessCheck returns the network.package_access readiness check.
// When --network is not set, the check is skipped (local-safe default).
func (cmd *ValidateCmd) runNetworkPackageAccessCheck(globals *Globals, pkg string) readinessCheck {
	const name = "network.package_access"

	if !cmd.Network {
		return readinessCheck{
			Name:    name,
			Status:  "skip",
			Message: "network probes skipped (pass --network to enable; requires --package and credentials)",
		}
	}

	if pkg == "" {
		return readinessCheck{
			Name:           name,
			Status:         "fail",
			Message:        "network probe requires --package",
			Recommendation: "Pass --package com.example.app with --network",
		}
	}

	ctx := authContext(globals)
	if ctx == nil {
		ctx = context.Background()
	}

	if err := validatePackageAccessProbe(ctx, globals, pkg); err != nil {
		return readinessCheck{
			Name:   name,
			Status: "fail",
			Message: fmt.Sprintf(
				"package access probe failed for %s: %v",
				pkg, err,
			),
			Recommendation: "Configure credentials (`gpd auth login --key /path/to/sa.json` or ADC) and grant the service account Android Publisher access for this app in Play Console",
		}
	}

	return readinessCheck{
		Name:    name,
		Status:  "pass",
		Message: fmt.Sprintf("package access OK for %s (edits.insert+edits.delete)", pkg),
	}
}

func defaultValidatePackageAccessProbe(ctx context.Context, globals *Globals, pkg string) error {
	client, err := createAPIClient(ctx, globals)
	if err != nil {
		return err
	}
	svc, err := client.AndroidPublisher()
	if err != nil {
		return err
	}
	return withTemporaryEdit(ctx, client, svc, pkg, func(string) error { return nil })
}

// runNetworkTrackCheck verifies the target track is visible via the Publisher API.
func (cmd *ValidateCmd) runNetworkTrackCheck(globals *Globals, pkg string) readinessCheck {
	const name = "network.track"
	if !cmd.Network {
		return readinessCheck{
			Name:    name,
			Status:  "skip",
			Message: "network probes skipped (pass --network to enable)",
		}
	}
	if pkg == "" {
		return readinessCheck{
			Name:           name,
			Status:         "fail",
			Message:        "track probe requires --package",
			Recommendation: "Pass --package with --network",
		}
	}
	ctx := authContext(globals)
	if ctx == nil {
		ctx = context.Background()
	}
	tracks, err := validateTrackProbe(ctx, globals, pkg)
	if err != nil {
		return readinessCheck{
			Name:           name,
			Status:         "fail",
			Message:        fmt.Sprintf("track list failed for %s: %v", pkg, err),
			Recommendation: "Ensure credentials can list tracks (Android Publisher + app access)",
		}
	}
	want := cmd.Track
	found := false
	for _, t := range tracks {
		if t == want {
			found = true
			break
		}
	}
	if !found {
		return readinessCheck{
			Name:           name,
			Status:         "fail",
			Message:        fmt.Sprintf("track %q not found among %v", want, tracks),
			Recommendation: "Use a valid track (internal/alpha/beta/production) or create the track in Play Console",
		}
	}
	return readinessCheck{
		Name:    name,
		Status:  "pass",
		Message: fmt.Sprintf("track %q present (listed %d tracks)", want, len(tracks)),
	}
}

// runNetworkListingCheck verifies a default-locale listing can be read (warn if empty).
func (cmd *ValidateCmd) runNetworkListingCheck(globals *Globals, pkg string) readinessCheck {
	const name = "network.listing"
	if !cmd.Network {
		return readinessCheck{
			Name:    name,
			Status:  "skip",
			Message: "network probes skipped (pass --network to enable)",
		}
	}
	if pkg == "" {
		return readinessCheck{
			Name:           name,
			Status:         "fail",
			Message:        "listing probe requires --package",
			Recommendation: "Pass --package with --network",
		}
	}
	ctx := authContext(globals)
	if ctx == nil {
		ctx = context.Background()
	}
	title, err := validateListingProbe(ctx, globals, pkg)
	if err != nil {
		return readinessCheck{
			Name:           name,
			Status:         "warn",
			Message:        fmt.Sprintf("listing probe failed for %s: %v", pkg, err),
			Recommendation: "Ensure store listing exists for at least one locale, or ignore if app is not listed yet",
		}
	}
	if strings.TrimSpace(title) == "" {
		return readinessCheck{
			Name:           name,
			Status:         "warn",
			Message:        "listing readable but title empty",
			Recommendation: "Set listing title via gpd publish listing update",
		}
	}
	return readinessCheck{
		Name:    name,
		Status:  "pass",
		Message: fmt.Sprintf("listing OK (title=%q)", title),
	}
}

func defaultValidateTrackProbe(ctx context.Context, globals *Globals, pkg string) ([]string, error) {
	client, err := createAPIClient(ctx, globals)
	if err != nil {
		return nil, err
	}
	svc, err := client.AndroidPublisher()
	if err != nil {
		return nil, err
	}
	out := make([]string, 0)
	err = withTemporaryEdit(ctx, client, svc, pkg, func(editID string) error {
		resp, listErr := svc.Edits.Tracks.List(pkg, editID).Context(ctx).Do()
		if listErr != nil {
			return listErr
		}
		out = make([]string, 0, len(resp.Tracks))
		for _, track := range resp.Tracks {
			if track != nil && track.Track != "" {
				out = append(out, track.Track)
			}
		}
		return nil
	})
	return out, err
}

func defaultValidateListingProbe(ctx context.Context, globals *Globals, pkg string) (string, error) {
	client, err := createAPIClient(ctx, globals)
	if err != nil {
		return "", err
	}
	svc, err := client.AndroidPublisher()
	if err != nil {
		return "", err
	}
	var title string
	err = withTemporaryEdit(ctx, client, svc, pkg, func(editID string) error {
		// Prefer en-US; fall back to the first listing if present.
		listing, getErr := svc.Edits.Listings.Get(pkg, editID, "en-US").Context(ctx).Do()
		if getErr == nil && listing != nil {
			title = listing.Title
			return nil
		}
		list, listErr := svc.Edits.Listings.List(pkg, editID).Context(ctx).Do()
		if listErr != nil {
			return listErr
		}
		if list == nil || len(list.Listings) == 0 {
			return fmt.Errorf("no store listings found")
		}
		title = list.Listings[0].Title
		return nil
	})
	return title, err
}

func pkgOrPlaceholder(pkg string) string {
	if pkg == "" {
		return "<package>"
	}
	return pkg
}

func validateArtifactFile(path string) []readinessCheck {
	out := make([]readinessCheck, 0, 3)
	info, err := os.Stat(path)
	if err != nil {
		return []readinessCheck{{
			Name:    "artifact.exists",
			Status:  "fail",
			Message: fmt.Sprintf("cannot stat file: %v", err),
		}}
	}
	if info.IsDir() {
		return []readinessCheck{{
			Name:    "artifact.exists",
			Status:  "fail",
			Message: "path is a directory, expected APK/AAB file",
		}}
	}
	out = append(out, readinessCheck{
		Name:    "artifact.exists",
		Status:  "pass",
		Message: fmt.Sprintf("file=%s size=%d", path, info.Size()),
	})

	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".aab", ".apk":
		out = append(out, readinessCheck{
			Name:    "artifact.type",
			Status:  "pass",
			Message: fmt.Sprintf("type=%s", strings.TrimPrefix(ext, ".")),
		})
	default:
		out = append(out, readinessCheck{
			Name:    "artifact.type",
			Status:  "fail",
			Message: fmt.Sprintf("unsupported extension %q (want .aab or .apk)", ext),
		})
	}

	if info.Size() == 0 {
		out = append(out, readinessCheck{
			Name:    "artifact.size",
			Status:  "fail",
			Message: "file is empty",
		})
	} else {
		out = append(out, readinessCheck{
			Name:    "artifact.size",
			Status:  "pass",
			Message: fmt.Sprintf("%d bytes", info.Size()),
		})
	}
	if info.Size() > 0 && (ext == ".aab" || ext == ".apk") {
		out = append(out, validateArtifactContainer(path, ext))
	}
	return out
}

func validateArtifactContainer(path, ext string) readinessCheck {
	name := "AndroidManifest.xml"
	if ext == ".aab" {
		name = "base/manifest/AndroidManifest.xml"
	}
	archive, err := zip.OpenReader(path)
	if err != nil {
		return readinessCheck{
			Name:           "artifact.container",
			Status:         "fail",
			Message:        fmt.Sprintf("file is not a readable %s archive: %v", strings.TrimPrefix(ext, "."), err),
			Recommendation: "Build a valid APK/AAB archive before publishing",
		}
	}
	defer func() { _ = archive.Close() }()

	for _, entry := range archive.File {
		if entry.Name != name {
			continue
		}
		file, openErr := entry.Open()
		if openErr != nil {
			return readinessCheck{Name: "artifact.container", Status: "fail", Message: fmt.Sprintf("cannot read %s: %v", name, openErr)}
		}
		bytesRead, readErr := io.Copy(io.Discard, file)
		closeErr := file.Close()
		if readErr != nil || closeErr != nil {
			return readinessCheck{Name: "artifact.container", Status: "fail", Message: fmt.Sprintf("cannot verify %s contents: %v", name, firstError(readErr, closeErr))}
		}
		if bytesRead == 0 {
			return readinessCheck{Name: "artifact.container", Status: "fail", Message: fmt.Sprintf("%s is empty", name)}
		}
		return readinessCheck{Name: "artifact.container", Status: "pass", Message: fmt.Sprintf("archive contains a readable %s", name)}
	}
	return readinessCheck{
		Name:           "artifact.container",
		Status:         "fail",
		Message:        fmt.Sprintf("archive is missing %s", name),
		Recommendation: "Build the APK/AAB with its Android manifest and re-run validation",
	}
}

func firstError(primary, secondary error) error {
	if primary != nil {
		return primary
	}
	return secondary
}

func validAndroidPackageName(pkg string) bool {
	parts := strings.Split(pkg, ".")
	if len(parts) < 2 {
		return false
	}
	for _, part := range parts {
		if part == "" || !isASCIILetter(part[0]) {
			return false
		}
		for i := 1; i < len(part); i++ {
			c := part[i]
			if !isASCIILetter(c) && (c < '0' || c > '9') && c != '_' {
				return false
			}
		}
	}
	return true
}

func isASCIILetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
