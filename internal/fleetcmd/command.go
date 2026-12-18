// Code generated from cli-tools/command by scripts/sync-command.py. DO NOT EDIT.

package command

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"

	"github.com/alecthomas/kong"
	"github.com/dl-alexandre/cli-tools/update"
)

// Config describes one binary. Model must return a fresh, unpopulated grammar.
type Config struct {
	Name, Version, Repository string
	Model                     func() any
	Credentials               [][]string
	LocalStatus               func() string
}

type Failure struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Hint      string `json:"hint"`
	Retryable bool   `json:"retryable"`
}

func fail(code, message, hint string, retryable bool) int {
	_ = json.NewEncoder(os.Stderr).Encode(map[string]Failure{"error": {code, message, hint, retryable}})
	if code == "usage" {
		return 2
	}
	return 1
}

func (c Config) usage(message string) int {
	return fail("usage", message, "Run "+c.Name+" schema to inspect commands and flags.", false)
}

// Start belongs at the executable boundary, before update checks or authentication.
// All service calls remain in the original CLI. A handled invocation terminates
// here so an invalid shared option can never fall through to a write operation.
func (c Config) Start() {
	args, code := c.prepare(os.Args[1:])
	if code >= 0 {
		os.Exit(code)
	}
	os.Args = append([]string{os.Args[0]}, args...)
}

func (c Config) prepare(args []string) ([]string, int) {
	// Record formats are scoped to offline metadata. Preserve native output
	// selectors for service commands (including gpd and gdrv).
	if len(args) >= 2 && (args[0] == "--output" || strings.HasPrefix(args[0], "--output=")) {
		_, format, inline := strings.Cut(args[0], "=")
		rest := args[1:]
		if !inline {
			format, rest = rest[0], rest[1:]
		}
		if format == "csv" || format == "table" || format == "markdown" {
			switch {
			case len(rest) == 1 && (rest[0] == "version" || rest[0] == "--version"):
				return nil, c.record(format, map[string]any{"name": c.Name, "version": c.Version})
			case slices.Equal(rest, []string{"doctor", "--offline"}), slices.Equal(rest, []string{"auth", "status", "--offline"}):
				return nil, c.record(format, c.diagnostics())
			}
		}
	}
	// Preserve native positional values, flags after --, and subcommand-specific
	// meanings (e.g. --output may be a file name and --json may be input).
	machine := false
	preview := false
	prefix := args
	for len(prefix) > 0 {
		key, value, inline := strings.Cut(prefix[0], "=")
		switch key {
		case "--dry-run":
			// These two tools already implement a root-level service-specific dry run.
			if c.Name == "aca" || c.Name == "gdrv" {
				goto done
			}
			if inline {
				return nil, c.usage("Use --dry-run without a value")
			}
			preview = true
			prefix = prefix[1:]
		case "--quiet", "--no-input":
			if inline {
				goto done
			}
			if key == "--quiet" && (c.Name == "gdrv" || c.Name == "gpd") && len(prefix) > 1 && !slices.Contains([]string{"--version", "version", "doctor", "schema"}, prefix[1]) {
				goto done
			}
			mode := os.O_RDONLY
			if key == "--quiet" {
				mode = os.O_WRONLY
			}
			file, err := os.OpenFile(os.DevNull, mode, 0)
			if err != nil {
				return nil, fail("io", "Cannot open null device", err.Error(), false)
			}
			if key == "--quiet" {
				os.Stdout = file
			} else {
				os.Stdin = file
			}
			prefix = prefix[1:]
		case "--profile", "--output":
			if key == "--profile" && (len(c.Credentials) == 0 || c.Name == "gdrv" || c.Name == "gpd" || c.Name == "x") {
				goto done
			}
			if !inline {
				if len(prefix) < 2 {
					return nil, c.usage("Missing value for " + key)
				}
				value = prefix[1]
			}
			if key == "--output" {
				if value != "json" {
					goto done
				}
				machine = true
			} else if err := c.selectProfile(value); err != nil {
				return nil, c.usage(err.Error())
			}
			prefix = prefix[1:]
			if !inline {
				prefix = prefix[1:]
			}
		default:
			goto done
		}
	}
done:
	args = prefix
	if preview {
		return nil, c.preview(args)
	}
	if len(args) == 0 {
		if machine {
			return nil, c.usage("Specify a command")
		}
		return args, -1
	}
	if len(args) == 3 && args[1] == "--output" && args[2] == "json" && (args[0] == "doctor" || args[0] == "version" || args[0] == "--version") {
		machine = true
		args = args[:1]
	}
	if len(args) == 1 && args[0] == "--version" {
		args = []string{"version"}
	}
	if len(args) == 1 && args[0] == "version" && !machine {
		return args, -1
	}
	// Never build a second parser on a normal service invocation.
	switch args[0] {
	case "schema", "doctor", "auth", "completion", "check-update", "--help", "-h", "version":
	default:
		if !machine {
			return args, -1
		}
	}
	model := c.Model()
	if model == nil {
		return nil, fail("schema", "Cannot build command tree", "Check the binary installation.", false)
	}
	parser, err := kong.New(model, kong.Name(c.Name), kong.Vars{"version": c.Version})
	if err != nil {
		return nil, fail("schema", "Cannot load command model", err.Error(), false)
	}
	root := parser.Model.Node
	native := func(path string) bool {
		n := root
		for _, name := range strings.Fields(path) {
			i := slices.IndexFunc(n.Children, func(ch *kong.Node) bool { return ch.Name == name })
			if i < 0 {
				return false
			}
			n = n.Children[i]
		}
		return true
	}
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(os.Stdout, "Automation: --version | schema | doctor --offline | auth status | completion bash | check-update")
		fmt.Fprintln(os.Stdout, "Prefix options: --output json (where supported), --dry-run, --no-input, --quiet")
		return args, -1
	}
	emit := func(v any) int {
		if err := json.NewEncoder(os.Stdout).Encode(v); err != nil {
			return fail("io", "Cannot write JSON", err.Error(), false)
		}
		return 0
	}
	help := func(usage string) ([]string, int) { fmt.Fprintln(os.Stdout, "Usage:", c.Name, usage); return nil, 0 }
	isHelp := func(arg string) bool { return arg == "--help" || arg == "-h" }
	if args[0] == "schema" && !native("schema") {
		if len(args) == 2 && isHelp(args[1]) {
			return help("schema")
		}
		if len(args) != 1 {
			return nil, c.usage("schema takes no arguments")
		}
		return nil, emit(c.schema(root))
	}
	if args[0] == "completion" {
		if len(args) == 2 && isHelp(args[1]) {
			return help("completion <bash|zsh|fish|powershell>")
		}
		if len(args) == 2 && !strings.HasPrefix(args[1], "-") {
			if err := c.schema(root).complete(os.Stdout, args[1]); err != nil {
				return nil, c.usage(err.Error())
			}
			return nil, 0
		}
		if !native("completion") {
			return nil, c.usage("Specify a completion shell")
		}
	}
	if args[0] == "version" && machine && len(args) == 1 {
		return nil, emit(map[string]string{"name": c.Name, "version": c.Version})
	}
	if args[0] == "auth" && !native("auth") && len(args) == 2 && isHelp(args[1]) {
		return help("auth status")
	}
	if args[0] == "doctor" && (!native("doctor") || slices.Contains(args, "--offline") || (machine && len(args) == 1)) ||
		len(args) >= 2 && args[0] == "auth" && args[1] == "status" && (!native("auth status") || slices.Contains(args, "--offline")) {
		rest := args[1:]
		if args[0] == "auth" {
			rest = rest[1:]
		}
		for _, a := range rest {
			if isHelp(a) {
				if args[0] == "auth" {
					return help("auth status")
				}
				return help("doctor [--offline]")
			}
			if a != "--offline" && a != "--json" && a != "--output=json" {
				return nil, c.usage("Unknown diagnostic option")
			}
		}
		return nil, emit(c.diagnostics())
	}
	if args[0] == "check-update" {
		switch {
		case native("check-updates") && !machine:
			args[0] = "check-updates"
		case native("update") && !native("check-update") && !machine:
			args[0] = "update"
		case !native("check-update") || c.Name == "usm" || machine:
			if len(args) == 2 && isHelp(args[1]) {
				return help("check-update [--force]")
			}
			if len(args) > 2 || (len(args) == 2 && args[1] != "--force") {
				return nil, c.usage("Expected check-update [--force]")
			}
			info, err := update.New(update.Config{BinaryName: c.Name, CurrentVersion: c.Version, GitHubRepo: c.Repository}).Check(len(args) == 2)
			if err != nil {
				return nil, fail("update", "Cannot check for updates", "Check network and release access.", true)
			}
			return nil, emit(info)
		}
	}
	if machine {
		// Prefer root formatting options, then local flags on the selected command.
		// Never reinterpret an output path or a request body as a format.
		ctx, err := kong.Trace(parser, args)
		if err != nil || ctx.Error != nil {
			return nil, c.usage("Invalid command or flags")
		}
		selected := ctx.Selected()
		if selected == nil {
			return nil, c.usage("Specify a command")
		}
		format := func(n *kong.Node) string {
			for _, f := range n.Flags {
				if n == root && f.Name == "output" && (c.Name == "gdrv" || c.Name == "gpd") {
					return "--output=json"
				}
				if f.Name == "format" && strings.Contains(strings.ToLower(f.Help+" "+f.Enum), "json") {
					return "--format=json"
				}
				if f.Name == "json" && f.Target.Kind() == reflect.Bool {
					return "--json"
				}
			}
			return ""
		}
		if flag := format(root); flag != "" {
			return append([]string{flag}, args...), -1
		}
		if flag := format(selected); flag != "" {
			idx := slices.Index(args, "--")
			if idx < 0 {
				idx = len(args)
			}
			return slices.Insert(args, idx, flag), -1
		}
		return nil, c.usage("This command does not declare JSON output")
	}
	return args, -1
}

func (c Config) record(format string, values map[string]any) int {
	if err := WriteRecord(os.Stdout, format, values); err != nil {
		return fail("io", "Cannot write report", err.Error(), false)
	}
	return 0
}
