// Command mcpsmoke gates and smoke-tests the MCP Server release.
//
// Run it from the repository root:
//
//	go run ./scripts/mcpsmoke gate --platform <p> --bundle <file> --version <X.Y.Z> --workdir <dir> [--timeout 90m]
//	go run ./scripts/mcpsmoke verify-tested --platform <p> --bundle <file> --version <X.Y.Z>
//	go run ./scripts/mcpsmoke smoke --channel <name> --exe <path> --version <X.Y.Z> [--require-metrics] [--wait-ready 0]
//	go run ./scripts/mcpsmoke report <channel>=<result>...
//
// gate runs real Sidecar setup and a manual repair from an unpacked MCPB Bundle
// on its own OS and needs all thirteen metrics after each. verify-tested proves
// that the bundle about to publish is the one the gate tested. smoke launches an
// installed CLI over stdio, discovers the tools, reads the workflow and measures
// a Document. report turns the channel jobs' results into one verdict.
//
// The platform is darwin-arm64 or windows-amd64. Exit codes: 0 on success, 1
// when a check fails (the output names the failing bundle phase or channel),
// and 2 on a usage error.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

var errUsage = errors.New("usage error")

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(stderr, "usage: mcpsmoke <gate|verify-tested|smoke|report> [flags]")
		return 2
	}
	var err error
	switch args[0] {
	case "gate":
		err = runGate(args[1:], stdout)
	case "verify-tested":
		err = runVerifyTested(args[1:], stdout)
	case "smoke":
		err = runSmoke(args[1:], stdout)
	case "report":
		err = runReport(args[1:], stdout)
	default:
		_, _ = fmt.Fprintf(stderr, "mcpsmoke: unknown subcommand %q\nusage: mcpsmoke <gate|verify-tested|smoke|report> [flags]\n", args[0])
		return 2
	}
	if err == nil {
		return 0
	}
	_, _ = fmt.Fprintf(stderr, "mcpsmoke %s: %v\n", args[0], err)
	if errors.Is(err, errUsage) {
		return 2
	}
	return 1
}

func newFlags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

func finish(fs *flag.FlagSet, args []string, required map[string]*string) error {
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w: %w", errUsage, err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("%w: unexpected arguments %q", errUsage, fs.Args())
	}
	for name, value := range required {
		if *value == "" {
			return fmt.Errorf("%w: --%s is required", errUsage, name)
		}
	}
	return nil
}

func runGate(args []string, stdout io.Writer) error {
	fs := newFlags("gate")
	platformName := fs.String("platform", "", "darwin-arm64 or windows-amd64")
	bundle := fs.String("bundle", "", "the .mcpb file")
	version := fs.String("version", "", "release version X.Y.Z")
	workdir := fs.String("workdir", "", "scratch directory")
	timeout := fs.Duration("timeout", 90*time.Minute, "bound on model setup and repair")
	if err := finish(fs, args, map[string]*string{"platform": platformName, "bundle": bundle, "version": version, "workdir": workdir}); err != nil {
		return err
	}
	if _, err := lookupPlatform(*platformName); err != nil {
		return err
	}
	result, err := Gate(context.Background(), GateOptions{Platform: *platformName, Bundle: *bundle, Version: *version, Workdir: *workdir, SetupTimeout: *timeout})
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stdout, "PASS gate %s sha256=%s setup=%s repair=%s metrics=%d/%d\n", result.Platform, result.SHA256, result.Setup, result.Repair, result.Metrics, len(metricKeys))
	return nil
}

func runVerifyTested(args []string, stdout io.Writer) error {
	fs := newFlags("verify-tested")
	platformName := fs.String("platform", "", "darwin-arm64 or windows-amd64")
	bundle := fs.String("bundle", "", "the .mcpb file")
	version := fs.String("version", "", "release version X.Y.Z")
	if err := finish(fs, args, map[string]*string{"platform": platformName, "bundle": bundle, "version": version}); err != nil {
		return err
	}
	if err := VerifyTested(*platformName, *bundle, *version); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stdout, "OK %s is the tested bundle\n", *bundle)
	return nil
}

func runSmoke(args []string, stdout io.Writer) error {
	fs := newFlags("smoke")
	channel := fs.String("channel", "", "install channel: homebrew, scoop or install-script")
	exe := fs.String("exe", "", "the installed sesame-street-reader executable")
	version := fs.String("version", "", "release version X.Y.Z")
	require := fs.Bool("require-metrics", false, "demand all thirteen metrics ok")
	timeout := fs.Duration("timeout", 15*time.Minute, "bound on each request")
	if err := finish(fs, args, map[string]*string{"channel": channel, "exe": exe, "version": version}); err != nil {
		return err
	}
	// The smoke checks a channel as shipped. It never grants consent to install.
	env := append(os.Environ(), "SESAME_MCP_AUTO_INSTALL=never")
	out := Probe(context.Background(), ProbeOptions{
		Channel: *channel, Exe: *exe, Env: env, WantVersion: *version, RequireMetrics: *require, CallTimeout: *timeout,
	})
	_, _ = fmt.Fprintln(stdout, out.String())
	if !out.OK() {
		return fmt.Errorf("channel %s failed", *channel)
	}
	return nil
}

func runReport(args []string, stdout io.Writer) error {
	results, err := parseChannelResults(args)
	if err != nil {
		return err
	}
	return Report(stdout, results)
}
