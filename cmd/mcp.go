package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
)

func init() {
	rootCmd.AddCommand(newMCPCommand())
}

// newMCPCommand builds the mcp command: an MCP server over stdio.
func newMCPCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Serve the writing tools to an MCP host over stdio",
		Long: `Serve the cognitive-load tools to a Model Context Protocol host.

The host starts this command and speaks JSON-RPC on its stdin and stdout.
Nothing else is written to stdout. Warnings and diagnostics go to stderr.
Files are read only under the directory the command starts in.

SESAME_MCP_AUTO_INSTALL selects ask (the default), always or never. Any other
value selects never and warns once on stderr.`,
		Example: `  sesame-street-reader mcp`,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 0 {
				return newUsageError("mcp takes no arguments, got %d", len(args))
			}
			return nil
		},
		RunE: runMCP,
	}
}

// runMCP owns the process stdout. The JSON-RPC transport gets the real stdout;
// every other writer to os.Stdout, including a stray fmt.Println, lands on
// stderr until the server stops.
func runMCP(cmd *cobra.Command, _ []string) error {
	startDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("find the startup directory: %w", err)
	}
	server := mcpserver.New(mcpserver.Config{
		Version:      rootCmd.Version,
		Env:          hostenv.New(startDir, processEnvironment()),
		StartDir:     startDir,
		PackagedRoot: sidecarRoot,
		Err:          cmd.ErrOrStderr(),
	})
	rpcOut, rpcIn := os.Stdout, os.Stdin
	os.Stdout = os.Stderr
	defer func() { os.Stdout = rpcOut }()
	return server.Run(commandContext(cmd), rpcIn, rpcOut)
}

// processEnvironment returns the process environment as a map.
func processEnvironment() map[string]string {
	vars := map[string]string{}
	for _, pair := range os.Environ() {
		if key, value, ok := strings.Cut(pair, "="); ok && key != "" {
			vars[key] = value
		}
	}
	return vars
}
