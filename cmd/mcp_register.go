package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostreg"
)

// newMCPRegisterCommand builds `mcp register`. It is an ordinary command, not
// the serving one: its stdout is for status, or for the one JSON object that
// Oh My Pi needs. It parses its own arguments because a folder marker takes any
// number of paths.
func newMCPRegisterCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "register --host <codex|pi|omp> [--auto-install <ask|always|never>] [--executable <path>] [--read-only <folder>...] [--writable <folder>...] [--writable-anywhere]",
		Short: "Opt in to the MCP server in one host",
		Long: `Save one per-user stdio server named sesame-street-reader in a host.

Installers never touch host settings. Run this only when you want the entry.

  --host codex   Codex 0.179.x, through "codex mcp add".
  --host pi      Pi 1.10.0 through 1.x, through "pi mcp add".
  --host omp     Oh My Pi 19.8.2 through 19.x. Prints one JSON object on stdout
                 to merge by hand. Status and steps go to stderr.

The entry saves a verified, stable absolute executable, the folder arguments
and SESAME_MCP_AUTO_INSTALL. Every session that uses it gets the same folders.

  --auto-install <mode>     ask (the default), always or never. The shell's own
                            SESAME_MCP_AUTO_INSTALL is ignored.
  --executable <path>       Absolute path of this binary. It overrides the
                            Homebrew, Scoop or Install Script path, and must be
                            this same file. Source builds need it.
  --read-only <folder>...   Read access to each absolute folder.
  --writable <folder>...    Read and write access to each absolute folder.
  --writable-anywhere       Read and write access to any folder. Cannot be
                            combined with --read-only or --writable. The
                            shell's own SESAME_MCP_WRITABLE_ANYWHERE is ignored.

With neither folder flag, the current directory is saved as read-only. A home or
filesystem-root directory is refused: name a folder. An empty folder group is
refused. An existing entry is never replaced or removed. If it differs or is
disabled, the command stops and prints recovery steps. If the host is missing or
unsupported, it prints manual setup and exits 1. Registration never starts model
setup. Restart the host afterwards.`,
		Example: `  sesame-street-reader mcp register --host codex
  sesame-street-reader mcp register --host pi --auto-install never --read-only "/Team Docs" /notes --writable /project
  sesame-street-reader mcp register --host omp --writable "/Team Drafts"
  sesame-street-reader mcp register --host omp --writable-anywhere`,
		DisableFlagParsing: true,
		RunE:               runMCPRegister,
	}
}

func runMCPRegister(cmd *cobra.Command, args []string) error {
	opts, help, err := hostreg.ParseArgs(args)
	if err != nil {
		return newUsageError("mcp register: %s", hostreg.UsageMessage(err))
	}
	if help {
		return cmd.Help()
	}
	startDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("find the registration directory: %w", err)
	}
	running, err := os.Executable()
	if err != nil {
		running = ""
	}
	err = hostreg.Run(commandContext(cmd), opts, hostreg.Deps{
		Env:      hostenv.New(startDir, processEnvironment()),
		Running:  running,
		StartDir: startDir,
		Stdout:   cmd.OutOrStdout(),
		Stderr:   cmd.ErrOrStderr(),
	})
	switch {
	case err == nil:
		return nil
	case errors.Is(err, hostreg.ErrUsage):
		return newUsageError("mcp register: %s", hostreg.UsageMessage(err))
	case errors.Is(err, hostreg.ErrNotRegistered):
		return fmt.Errorf("mcp register: %s was not registered; see the steps above", opts.Host)
	}
	return fmt.Errorf("mcp register: %w", err)
}
