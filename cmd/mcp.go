package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
)

func init() {
	rootCmd.AddCommand(newMCPCommand())
}

// newMCPCommand builds the mcp command: an MCP server over stdio. It parses its
// own arguments because a folder marker takes any number of paths, which a
// string flag cannot.
func newMCPCommand() *cobra.Command {
	server := &cobra.Command{
		Use:   "mcp [--read-only <folder>...] [--writable <folder>...]",
		Short: "Serve the writing tools to an MCP host over stdio",
		Long: `Serve the cognitive-load tools to a Model Context Protocol host.

The host starts this command and speaks JSON-RPC on its stdin and stdout.
Nothing else is written to stdout. Warnings and diagnostics go to stderr.

Folder Grants choose the folders the server may read:

  --read-only <folder>...   Read access to each absolute folder and its subtree.
  --writable <folder>...    Read and write access to each absolute folder.

A marker starts a group of paths that ends at the next flag. Repeat a marker to
add more. Keep each path as one argument, spaces included. An empty group adds
no paths. Giving either group replaces the default, which is read-only access
to the folder the command starts in. A folder given in both groups, a missing
folder and a relative path stop startup. Tool arguments cannot widen a grant,
and neither can the roots an MCP host offers.

SESAME_MCP_AUTO_INSTALL selects ask (the default), always or never. Any other
value selects never and warns once on stderr.`,
		Example: `  sesame-street-reader mcp
  sesame-street-reader mcp --read-only "/Team Docs" /notes
  sesame-street-reader mcp --read-only "/Team Docs" --writable "/Team Drafts"`,
		DisableFlagParsing: true,
		// ParseArgs owns every argument, so Cobra's subcommand check stays out.
		Args: cobra.ArbitraryArgs,
		// The server keeps serving when telemetry setup or export fails, exports
		// only allowlisted attributes and owns one bounded final flush.
		Annotations: map[string]string{telemetryServesAnnotation: "true"},
		RunE:        runMCP,
	}
	server.AddCommand(newMCPRegisterCommand())
	return server
}

// runMCP owns the process stdout. The JSON-RPC transport gets the real stdout;
// every other writer to os.Stdout, including a stray fmt.Println, lands on
// stderr until the server stops.
func runMCP(cmd *cobra.Command, args []string) error {
	folders, help, err := grants.ParseArgs(args)
	if err != nil {
		return newUsageError("mcp: %v", err)
	}
	if help {
		return cmd.Help()
	}
	startDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("find the startup directory: %w", err)
	}
	folderGrants, err := grants.New(startDir, folders)
	if err != nil {
		return newUsageError("mcp: %v", err)
	}
	// Server.Close releases the grants once Run starts; this covers every
	// earlier exit and is safe to repeat.
	defer folderGrants.Close()
	server := mcpserver.New(mcpserver.Config{
		Version:      rootCmd.Version,
		Env:          hostenv.New(startDir, processEnvironment()),
		StartDir:     startDir,
		Grants:       folderGrants,
		PackagedRoot: sidecarRoot,
		Err:          cmd.ErrOrStderr(),
		Tracer:       tracer(),
		Meter:        meter(),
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
