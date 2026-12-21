// Command mcpb assembles and validates the two MCPB Bundles: macOS arm64 and
// Windows x64. Each bundle holds the executable, the pinned platform uv, its
// licences and a manifest that exposes the folder lists and the setup mode.
//
// Run it from the repository root:
//
//	go run ./scripts/mcpb check-uv-pins [--root <repo>]
//	go run ./scripts/mcpb assemble --platform <p> --version <X.Y.Z> --exe <exe> --uv-archive <archive> --out <dir> [--root <repo>]
//	go run ./scripts/mcpb verify --platform <p> --bundle <file> --uv-archive <archive> [--root <repo>]
//
// The platform is darwin-arm64 or windows-amd64. Exit codes: 0 on success, 1
// when a check fails, and 2 on a usage error. A failed assemble writes nothing.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// subcommand is one entry of the dispatch table.
type subcommand struct {
	summary string
	run     func(args []string, stdout io.Writer) error
}

var subcommands = map[string]subcommand{
	"assemble":      {summary: "build an MCPB Bundle and its .sha256 from a verified uv archive", run: runAssemble},
	"check-uv-pins": {summary: "check that the Windows and macOS uv pins are in step", run: runCheckUVPins},
	"verify":        {summary: "validate an MCPB Bundle, rejecting a corrupt archive", run: runVerify},
}

// errUsage marks a command-line mistake (exit 2) rather than a failed check.
var errUsage = errors.New("usage error")

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, usage())
		return 2
	}
	cmd, ok := subcommands[args[0]]
	if !ok {
		_, _ = fmt.Fprintf(stderr, "mcpb: unknown subcommand %q\n%s", args[0], usage())
		return 2
	}
	if err := cmd.run(args[1:], stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "mcpb %s: %v\n", args[0], err)
		if errors.Is(err, errUsage) {
			return 2
		}
		return 1
	}
	return 0
}

func usage() string {
	names := make([]string, 0, len(subcommands))
	for name := range subcommands {
		names = append(names, name)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("usage: mcpb <subcommand> [flags]\n\nsubcommands:\n")
	for _, name := range names {
		fmt.Fprintf(&b, "  %-14s %s\n", name, subcommands[name].summary)
	}
	return b.String()
}

func newFlagSet(name string) *flag.FlagSet {
	return flag.NewFlagSet(name, flag.ContinueOnError)
}

// parseFlags parses a subcommand's flags and rejects stray positional
// arguments. Flag errors are wrapped in errUsage.
func parseFlags(fs *flag.FlagSet, args []string) error {
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w: %w", errUsage, err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("%w: unexpected arguments %q", errUsage, fs.Args())
	}
	return nil
}
