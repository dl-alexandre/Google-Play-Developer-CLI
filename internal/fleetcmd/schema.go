// Code generated from cli-tools/command by scripts/sync-command.py. DO NOT EDIT.

// Package command adds offline discovery and automation conventions to Kong CLIs.
package command

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/alecthomas/kong"
)

// Parameter describes a flag or positional argument. Never serialize the target
// or default value: these can contain credentials from config or the environment.
type Parameter struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Help     string   `json:"help,omitempty"`
	Required bool     `json:"required,omitempty"`
	Enum     string   `json:"enum,omitempty"`
	Aliases  []string `json:"aliases,omitempty"`
	Short    string   `json:"short,omitempty"`
}

type Command struct {
	Path      string      `json:"path"`
	Help      string      `json:"help"`
	Aliases   []string    `json:"aliases,omitempty"`
	Flags     []Parameter `json:"flags"`
	Arguments []Parameter `json:"arguments"`
	Example   string      `json:"example"`
}

type Schema struct {
	SchemaVersion int         `json:"schema_version"`
	Name          string      `json:"name"`
	Version       string      `json:"version"`
	Flags         []Parameter `json:"flags"`
	Commands      []Command   `json:"commands"`
}

func parameter(v *kong.Value) Parameter {
	p := Parameter{Name: v.Name, Type: v.Target.Type().String(), Help: v.Help, Required: v.Required, Enum: v.Enum}
	if f := v.Flag; f != nil {
		p.Aliases = f.Aliases
		if f.Short != 0 {
			p.Short = string(f.Short)
		}
	}
	return p
}

func flags(n *kong.Node) []Parameter {
	result := []Parameter{}
	for _, f := range n.Flags {
		if !f.Hidden {
			result = append(result, parameter(f.Value))
		}
	}
	return result
}

func (s Schema) has(path string) bool {
	for _, c := range s.Commands {
		if c.Path == path {
			return true
		}
	}
	return false
}

func (s *Schema) add(path, help string) *Command {
	for i := range s.Commands {
		if s.Commands[i].Path == path {
			return &s.Commands[i]
		}
	}
	s.Commands = append(s.Commands, Command{Path: path, Help: help, Flags: []Parameter{}, Arguments: []Parameter{}, Example: s.Name + " " + path + " --help"})
	return &s.Commands[len(s.Commands)-1]
}

func (s *Schema) walk(n *kong.Node, prefix string) {
	for _, node := range n.Children {
		if node.Hidden {
			continue
		}
		path := strings.TrimSpace(prefix + " " + node.Name)
		cmd := s.add(path, node.Help)
		cmd.Aliases = node.Aliases
		cmd.Flags = flags(node)
		for _, arg := range node.Positional {
			cmd.Arguments = append(cmd.Arguments, parameter(arg))
		}
		s.walk(node, path)
	}
}

func hasFlag(params []Parameter, name string) bool {
	for _, p := range params {
		if p.Name == name {
			return true
		}
	}
	return false
}

func (c Config) schema(root *kong.Node) Schema {
	s := Schema{SchemaVersion: 1, Name: c.Name, Version: c.Version, Flags: flags(root)}
	s.walk(root, "")
	for _, p := range []Parameter{
		{Name: "version", Type: "bool", Help: "Show the installed version"},
		{Name: "output", Type: "string", Help: "Prefix a command with --output json for machine output where supported"},
		{Name: "dry-run", Type: "bool", Help: "Before a service command, preview syntax only without running it"},
		{Name: "quiet", Type: "bool", Help: "Suppress standard output"},
		{Name: "no-input", Type: "bool", Help: "Disable standard input without granting confirmation"},
	} {
		if !hasFlag(s.Flags, p.Name) {
			s.Flags = append(s.Flags, p)
		}
	}
	if len(c.Credentials) > 0 && !hasFlag(s.Flags, "profile") {
		s.Flags = append(s.Flags, Parameter{Name: "profile", Type: "string", Help: "Select named environment credentials before the command"})
	}
	s.add("schema", "Print the machine-readable command tree").Example = c.Name + " schema"
	doctor := s.add("doctor", "Inspect local settings without contacting the service")
	doctor.Flags = append(doctor.Flags, Parameter{Name: "offline", Type: "bool", Help: "Only inspect local runtime and credential sources"})
	doctor.Example = c.Name + " doctor --offline"
	s.add("auth", "Authentication")
	status := s.add("auth status", "Report local credential sources")
	status.Flags = append(status.Flags, Parameter{Name: "offline", Type: "bool", Help: "Check local credential sources without contacting a service"})
	s.add("version", "Show the installed version").Example = c.Name + " --version"
	if !s.has("check-update") {
		check := s.add("check-update", "Check for a newer release")
		for _, original := range s.Commands {
			if original.Path == "check-updates" || original.Path == "update" {
				check.Flags = original.Flags
			}
		}
		if len(check.Flags) == 0 {
			check.Flags = []Parameter{{Name: "force", Type: "bool", Help: "Bypass the update cache"}}
		}
	}
	comp := s.add("completion", "Generate a shell completion script")
	if len(comp.Arguments) == 0 && !s.has("completion bash") {
		comp.Arguments = []Parameter{{Name: "shell", Type: "string", Required: true, Enum: "bash,zsh,fish,powershell"}}
	}
	return s
}

// Only static grammar identifiers may be interpolated into shell programs.
var identifier = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_-]*$`)

func (s Schema) complete(w io.Writer, shell string) error {
	if !identifier.MatchString(s.Name) {
		return fmt.Errorf("invalid binary name")
	}
	words := []string{}
	add := func(word, prefix string) {
		if identifier.MatchString(word) {
			words = append(words, prefix+word)
		}
	}
	for _, p := range s.Flags {
		add(p.Name, "--")
	}
	for _, cmd := range s.Commands {
		for _, part := range strings.Fields(cmd.Path) {
			add(part, "")
		}
		for _, a := range cmd.Aliases {
			add(a, "")
		}
		for _, p := range cmd.Flags {
			add(p.Name, "--")
			for _, alias := range p.Aliases {
				add(alias, "--")
			}
		}
	}
	slices.Sort(words)
	list := strings.Join(slices.Compact(words), " ")
	var script string
	switch shell {
	case "bash":
		script = fmt.Sprintf("complete -W '%s' %s\n", list, s.Name)
	case "zsh":
		script = fmt.Sprintf("#compdef %s\n_arguments '*: :(%s)'\n", s.Name, list)
	case "fish":
		script = fmt.Sprintf("complete -c %s -f -a '%s'\n", s.Name, list)
	case "powershell":
		script = fmt.Sprintf("Register-ArgumentCompleter -Native -CommandName '%s' -ScriptBlock { param($wordToComplete) '%s'.Split(' ') | Where-Object { $_.StartsWith($wordToComplete) } }\n", s.Name, list)
	default:
		return fmt.Errorf("expected bash, zsh, fish or powershell")
	}
	_, err := io.WriteString(w, script)
	return err
}

// Complete supports native Kong command handlers when a global option precedes
// completion. Use the parsed model so aliases and new commands stay current.
func Complete(ctx *kong.Context, shell string) error {
	c := Config{Name: ctx.Model.Name}
	return c.schema(ctx.Model.Node).complete(ctx.Stdout, shell)
}
