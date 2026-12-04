package cmd

import "github.com/spf13/cobra"

// version is the release this binary was built from. A release build sets it
// with -ldflags -X.
var version = "dev"

var rootCmd = &cobra.Command{
	Use:     "sesame-street-reader",
	Version: version,
	Short:   "Readability metrics for English text",
	Long: `sesame-street-reader scores English text with the readability metrics of
Python textstat (en_US defaults), without needing Python at runtime.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	rootCmd.SetFlagErrorFunc(usageFlagError)
}

// Execute runs the root command. main prints any returned error and exits with
// ExitCode(err).
func Execute() error {
	return rootCmd.Execute()
}

// RootCommand exposes the root command for tests and for embedding.
func RootCommand() *cobra.Command {
	return rootCmd
}
