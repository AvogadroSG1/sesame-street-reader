// Command release-windows prepares and checks the Windows release inputs:
// the bundled uv pin (packaging/windows/uv.env) and the Scoop manifest
// rendered from packaging/windows/scoop/sesame-street-reader.json.
//
// Run it from the repository root:
//
//	go run ./scripts/release-windows check-uv-pin [--env <file>]
//	go run ./scripts/release-windows render-scoop --version <vX.Y.Z|X.Y.Z> (--sha256 <hex> | --sha256-file <file>) [--template <file>] --out <file>
//
// Exit codes: 0 on success, 1 when a check or render fails, and 2 on a usage
// error. A failed render writes nothing.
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

// subcommand is one entry of the dispatch table. New release steps (for
// example assemble-zip and verify-zip) register here.
type subcommand struct {
	summary string
	run     func(args []string, stdout io.Writer) error
}

var subcommands = map[string]subcommand{
	"check-uv-pin": {summary: "validate the bundled uv pin and its vendored licences", run: runCheckUVPin},
	"render-scoop": {summary: "render the Scoop manifest for a release", run: runRenderScoop},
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
		_, _ = fmt.Fprintf(stderr, "release-windows: unknown subcommand %q\n%s", args[0], usage())
		return 2
	}
	if err := cmd.run(args[1:], stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "release-windows %s: %v\n", args[0], err)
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
	b.WriteString("usage: release-windows <subcommand> [flags]\n\nsubcommands:\n")
	for _, name := range names {
		fmt.Fprintf(&b, "  %-14s %s\n", name, subcommands[name].summary)
	}
	return b.String()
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
