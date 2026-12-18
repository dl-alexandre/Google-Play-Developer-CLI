// Code generated from cli-tools/command by scripts/sync-command.py. DO NOT EDIT.

package command

import (
	"encoding/json"
	"os"

	"github.com/alecthomas/kong"
)

// preview never calls Parse or Run. Even AfterApply may load credentials,
// create files or start services. Trace validates grammar only. Omit argument
// values, which can include tokens, post text and personally identifying data.
func (c Config) preview(args []string) int {
	model := c.Model()
	if model == nil {
		return c.usage("Cannot construct the command model")
	}
	parser, err := kong.New(model, kong.Name(c.Name), kong.Vars{"version": c.Version})
	if err != nil {
		return c.usage("Cannot construct the command model")
	}
	ctx, err := kong.Trace(parser, args)
	if err != nil || ctx.Error != nil || ctx.Selected() == nil || !ctx.Selected().Leaf() {
		return c.usage("Specify a valid command to preview")
	}
	options := []string{}
	for _, step := range ctx.Path {
		if step.Flag != nil {
			options = append(options, "--"+step.Flag.Name)
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(map[string]any{
		"dry_run": true, "executed": false, "name": c.Name, "command": ctx.Command(),
		"operation": ctx.Selected().Help, "options": options,
		"scope": "Command syntax only. No service, permission, or payload validation.",
	}); err != nil {
		return fail("io", "Cannot write preview", err.Error(), false)
	}
	return 0
}
