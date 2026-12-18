// Code generated from cli-tools/command by scripts/sync-command.py. DO NOT EDIT.

package command

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"text/tabwriter"
)

// WriteRecord renders a single diagnostic record. JSON preserves types. The
// other formats sort field names so a series of reports can be compared.
func WriteRecord(w io.Writer, format string, record map[string]any) error {
	if format == "" || format == "json" {
		return json.NewEncoder(w).Encode(record)
	}
	keys := slices.Sorted(maps.Keys(record))
	values := make([]string, len(keys))
	for i, k := range keys {
		if names, ok := record[k].([]string); ok {
			values[i] = strings.Join(names, ", ")
		} else {
			values[i] = fmt.Sprint(record[k])
		}
	}
	switch format {
	case "csv":
		return csv.NewWriter(w).WriteAll([][]string{keys, values})
	case "table":
		tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
		for i, k := range keys {
			if _, err := fmt.Fprintf(tw, "%s\t%s\n", k, values[i]); err != nil {
				return err
			}
		}
		return tw.Flush()
	case "markdown":
		escape := strings.NewReplacer("|", "\\|", "\n", "<br>", "\r", "")
		if _, err := io.WriteString(w, "| Field | Value |\n| --- | --- |\n"); err != nil {
			return err
		}
		for i, k := range keys {
			if _, err := fmt.Fprintf(w, "| %s | %s |\n", escape.Replace(k), escape.Replace(values[i])); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("unknown record format %q", format)
	}
}
