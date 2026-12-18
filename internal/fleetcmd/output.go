// Code generated from cli-tools/command by scripts/sync-command.py. DO NOT EDIT.

package command

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/alecthomas/kong"
)

// MachineOutput recognizes output selectors, stopping at the argument terminator.
// Callers whose --json option denotes an input body should pass false.
func MachineOutput(args []string, jsonFlag bool) bool {
	for i, arg := range args {
		if arg == "--" {
			break
		}
		if arg == "--json" && jsonFlag || arg == "--format=json" || arg == "--output=json" {
			return true
		}
		if (arg == "--output" || arg == "--format") && i+1 < len(args) && args[i+1] == "json" {
			return true
		}
	}
	return false
}

// AllowNotice keeps older update clients from putting notices in data streams.
func AllowNotice() bool {
	info, err := os.Stdout.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0 && !MachineOutput(os.Args[1:], true)
}

// Report respects the native exit code at the call site. Cancellation and
// timeouts never imply that an operation is safe to repeat.
func Report(err error, machine bool) {
	if !machine {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return
	}
	code, hint := "command", "Check command options and local configuration with doctor --offline."
	switch {
	case errors.Is(err, context.Canceled):
		code, hint = "cancelled", "Check the operation state before retrying."
	case errors.Is(err, context.DeadlineExceeded):
		code, hint = "timeout", "Verify whether the operation completed before retrying."
	case errors.Is(err, os.ErrPermission):
		code, hint = "permission", "Check access to the requested resource."
	case errors.Is(err, os.ErrNotExist):
		code, hint = "not_found", "Check the requested path."
	case strings.Contains(strings.ToLower(err.Error()), "credentials not configured"):
		code, hint = "authentication", "Run auth status and configure credentials."
	}
	fail(code, err.Error(), hint, false)
}

// Parse uses Kong's standard parser but keeps usage text off stdout on errors.
func Parse(model any, options ...kong.Option) *kong.Context {
	parser := kong.Must(model, options...)
	ctx, err := parser.Parse(os.Args[1:])
	if err != nil {
		if MachineOutput(os.Args[1:], true) {
			os.Exit(fail("usage", "Invalid arguments or configuration", "Run "+parser.Model.Name+" schema to inspect flags.", false))
		}
		parser.Errorf("%s", err)
		os.Exit(2)
	}
	return ctx
}
