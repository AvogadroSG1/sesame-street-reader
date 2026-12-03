package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

func init() {
	rootCmd.AddCommand(newPreferencesCommand())
}

func newPreferencesCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "preferences",
		Short: "Manage cognitive load metric preferences",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 0 {
				return newUsageError("unknown preferences subcommand %q", args[0])
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	command.SetFlagErrorFunc(usageFlagError)
	command.AddCommand(newPreferencesInitCommand(), newPreferencesSetCommand(), newPreferencesUnsetCommand(), newPreferencesListCommand())
	return command
}

func preferencesScopeFlags(command *cobra.Command, scope *preferences.WriteScope, visible bool) {
	command.Flags().BoolVar(&scope.User, "user", false, "write user preferences")
	command.Flags().StringVar(&scope.Dir, "dir", "", "write project preferences in this directory")
	if visible {
		command.Flags().BoolVar(&scope.Visible, "visible", false, "create a visible project file")
	}
}

func preferencesWriteError(err error) error {
	var usage *preferences.UsageError
	if errors.As(err, &usage) {
		return newUsageError("%s", usage.Error())
	}
	return err
}

func recordSpanError(span trace.Span, err error) {
	if err == nil {
		return
	}
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}

func newPreferencesInitCommand() *cobra.Command {
	var scope preferences.WriteScope
	command := &cobra.Command{
		Use:   "init",
		Short: "Create an empty preferences template",
		RunE: func(cmd *cobra.Command, args []string) (runErr error) {
			_, span := tracer().Start(commandContext(cmd), "preferences.init")
			defer func() {
				recordSpanError(span, runErr)
				span.End()
			}()
			if len(args) != 0 {
				return newUsageError("preferences init takes no arguments")
			}
			scope.DirSet = cmd.Flags().Changed("dir")
			path, created, err := preferences.Init(scope)
			if err != nil {
				return preferencesWriteError(err)
			}
			if created {
				_, err = fmt.Fprintf(cmd.OutOrStdout(), "wrote %s\n", printable(path))
			} else {
				_, err = fmt.Fprintf(cmd.ErrOrStderr(), "kept %s: existing entry was not overwritten\n", printable(path))
			}
			return err
		},
	}
	command.SetFlagErrorFunc(usageFlagError)
	preferencesScopeFlags(command, &scope, true)
	return command
}

func newPreferencesSetCommand() *cobra.Command {
	var scope preferences.WriteScope
	command := &cobra.Command{
		Use:   "set <key=value>...",
		Short: "Set metric targets",
		RunE: func(cmd *cobra.Command, args []string) (runErr error) {
			_, span := tracer().Start(commandContext(cmd), "preferences.set")
			defer func() {
				recordSpanError(span, runErr)
				span.End()
			}()
			scope.DirSet = cmd.Flags().Changed("dir")
			path, err := preferences.Set(scope, args)
			if err != nil {
				return preferencesWriteError(err)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "updated %s\n", printable(path))
			return err
		},
	}
	command.SetFlagErrorFunc(usageFlagError)
	preferencesScopeFlags(command, &scope, true)
	return command
}

func newPreferencesUnsetCommand() *cobra.Command {
	var scope preferences.WriteScope
	var all bool
	command := &cobra.Command{
		Use:   "unset <key>... | --all",
		Short: "Remove metric targets",
		RunE: func(cmd *cobra.Command, args []string) (runErr error) {
			_, span := tracer().Start(commandContext(cmd), "preferences.unset")
			defer func() {
				recordSpanError(span, runErr)
				span.End()
			}()
			scope.DirSet = cmd.Flags().Changed("dir")
			path, changed, err := preferences.Unset(scope, args, all)
			if err != nil {
				return preferencesWriteError(err)
			}
			action := "unchanged"
			if changed {
				action = "updated"
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", action, printable(path))
			return err
		},
	}
	command.SetFlagErrorFunc(usageFlagError)
	preferencesScopeFlags(command, &scope, false)
	command.Flags().BoolVar(&all, "all", false, "remove all targets")
	return command
}

func newPreferencesListCommand() *cobra.Command {
	var userOnly, asJSON bool
	command := &cobra.Command{
		Use:   "list [path]",
		Short: "List effective metric targets",
		RunE: func(cmd *cobra.Command, args []string) (runErr error) {
			_, span := tracer().Start(commandContext(cmd), "preferences.list")
			defer func() {
				recordSpanError(span, runErr)
				span.End()
			}()
			if len(args) > 1 {
				return newUsageError("preferences list accepts at most one path")
			}
			if userOnly && len(args) != 0 {
				return newUsageError("preferences list --user cannot be combined with a path")
			}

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
		var value string
		if v, ok := target.IntValue(); ok {
			value = preferences.FormatIntTarget(v)
		} else if v, ok := target.FloatValue(); ok {
			value = preferences.FormatFloatTarget(v)
		} else {
			value = fmt.Sprint(target.Value)
		}
		table.rows = append(table.rows, []string{metric.Key, value, preferences.SourceLabel(target.Source), printable(target.Path)})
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
