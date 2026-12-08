// Command parity captures and compares `cogload` output for the cross-OS
// parity gate (.github/workflows/parity.yml).
//
// Run it from the repository root:
//
//	go run ./scripts/parity manifest [--full] [--manifest <file>]
//	go run ./scripts/parity capture --binary <path> --out <dir> [--config-root <dir>] [--crlf] [--manifest <file>] [--full]
//	go run ./scripts/parity compare <dirA> <dirB>
//
// Exit codes: 0 on success, 1 when a capture or comparison fails, and 2 on a
// usage or I/O error.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	defaultManifest = "testdata/parity/manifest.txt"
	fullManifest    = "testdata/parity/full-manifest.txt"
	userConfigDir   = "testdata/parity/user-config"
	cascadeDir      = "testdata/parity/cascade"
	hostFile        = "host.json"
)

// errFailed marks a run that completed but found failures; its details are
// already printed on stdout.
var errFailed = errors.New("parity check failed")

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(stderr, "usage: parity <manifest|capture|compare> [flags]")
		return 2
	}
	var err error
	switch args[0] {
	case "manifest":
		err = runManifest(args[1:], stdout)
	case "capture":
		err = runCapture(args[1:], stdout)
	case "compare":
		err = runCompare(args[1:], stdout)
	default:
		err = fmt.Errorf("unknown subcommand %q: want manifest, capture or compare", args[0])
	}
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errFailed):
		return 1
	default:
		_, _ = fmt.Fprintln(stderr, "parity:", err)
		return 2
	}
}
