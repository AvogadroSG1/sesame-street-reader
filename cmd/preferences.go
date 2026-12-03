package cmd

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

func init() {
	rootCmd.AddCommand(newPreferencesCommand())
}

func newPreferencesCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "preferences",
		Short: "Inspect cognitive load metric preferences",
	}
	command.SetFlagErrorFunc(usageFlagError)
	command.AddCommand(newPreferencesListCommand())
	return command
}

func newPreferencesListCommand() *cobra.Command {
	var userOnly, asJSON bool
	command := &cobra.Command{
		Use:   "list [path]",
		Short: "List effective metric targets",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 1 {
				return newUsageError("preferences list accepts at most one path")
			}
			if userOnly && len(args) != 0 {
				return newUsageError("preferences list --user cannot be combined with a path")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			_, span := tracer().Start(commandContext(cmd), "preferences.list")
			defer span.End()

			var payload preferences.PreferencesPayload
			var err error
			if userOnly {
				payload, err = preferences.LoadUser()
			} else {
				path := "."
				if len(args) != 0 {
					path = args[0]
				}
				payload, err = preferences.LoadForPath(path)
			}
			if err != nil {
				return err
			}
			if asJSON {
				encoder := json.NewEncoder(cmd.OutOrStdout())
				encoder.SetIndent("", "  ")
				if err := encoder.Encode(payload); err != nil {
					return fmt.Errorf("write preferences JSON: %w", err)
				}
				return nil
			}
			return writePreferencesListTable(cmd.OutOrStdout(), payload)
		},
	}
	command.SetFlagErrorFunc(usageFlagError)
	command.Flags().BoolVar(&userOnly, "user", false, "inspect user preferences only")
	command.Flags().BoolVar(&asJSON, "json", false, "print JSON instead of a table")
	return command
}

func writePreferencesListTable(out io.Writer, payload preferences.PreferencesPayload) error {
	table := textTable{columns: []tableColumn{
		{header: "METRIC"},
		{header: "TARGET VALUE", right: true},
		{header: "SOURCE"},
		{header: "PATH"},
	}}
	for _, metric := range preferences.Metrics {
		target, ok := payload.Get(metric.Key)
		if !ok {
			continue
		}
		source := "project config"
		if target.Source == "user" {
			source = "user preferences"
		}
		table.rows = append(table.rows, []string{metric.Key, fmt.Sprint(target.Value), source, printable(target.Path)})
	}
	if len(table.rows) == 0 {
		if _, err := fmt.Fprintln(out, "No targets configured."); err != nil {
			return fmt.Errorf("write preferences: %w", err)
		}
		for _, file := range payload.Files {
			if _, err := fmt.Fprintf(out, "%s: %s\n", file.Source, printable(file.Path)); err != nil {
				return fmt.Errorf("write preferences: %w", err)
			}
		}
		return nil
	}
	w := &lineWriter{out: out}
	table.write(w)
	if w.err != nil {
		return fmt.Errorf("write preferences table: %w", w.err)
	}
	return nil
}
