package hostreg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

var errBusy = errors.New("another registration holds the lock")

// lockWait is how long a run waits for another registration of the same host.
const lockWait = 30 * time.Second

func isWindows() bool { return runtime.GOOS == "windows" }

// acquire serializes registrations for one user and host. The lock lives in the
// user cache directory.
func acquire(ctx context.Context, env hostenv.Env, host string) (release func(), err error) {
	cache, err := env.UserCacheDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(cache, ServerName)
	if err := os.MkdirAll(env.Path(dir), 0o755); err != nil {
		return nil, errors.New("the lock folder cannot be created")
	}
	lock, err := lockWithin(ctx, env.Path(filepath.Join(dir, "register-"+host+".lock")), lockWait)
	if err != nil {
		return nil, err
	}
	return lock.release, nil
}

// duplicateWarning follows every automatic outcome.
const duplicateWarning = "Note: project overrides, Pi adapters and MCPB installs can mask or duplicate this entry, and a host check cannot see every source. Inspect the active host before enabling a second copy, and keep one active source per host.\n"

func removalCommand(host string) string {
	switch host {
	case HostCodex:
		return "codex mcp remove " + ServerName
	case HostPi:
		return "pi mcp remove " + ServerName
	}
	return "/mcp remove " + ServerName + " --scope user"
}

// manualSetup lists the stdio settings to enter by hand.
func manualSetup(p plan) string {
	var b strings.Builder
	b.WriteString("Manual setup: add one per-user stdio server named " + ServerName + " with these settings.\n")
	if p.command == "" {
		b.WriteString("  command: the absolute path of the sesame-street-reader you want the host to start.\n")
		b.WriteString("           Find it with `which sesame-street-reader` (macOS, Linux) or `Get-Command sesame-street-reader` (Windows).\n")
	} else {
		b.WriteString("  command: " + p.command + "\n")
	}
	args, _ := json.Marshal(p.args)
	b.WriteString("  args:    " + string(args) + "\n")
	b.WriteString("  env:     " + ConsentVariable + "=" + p.mode + "\n")
	return b.String()
}

// manualRemoval says how to remove the entry again.
func manualRemoval(host string) string {
	if host == HostOMP {
		return "To remove it later, run `" + removalCommand(host) + "` in the same interactive profile.\n"
	}
	return "To remove it later, run `" + removalCommand(host) + "`. Inspect the entry first. For a changed path, grant or consent mode, remove the old entry and register again.\n"
}

// fail reports a problem that stops automatic registration, prints the manual
// steps and returns ErrNotRegistered. display is the host's display name, or ""
// when no host was involved.
func fail(deps Deps, p plan, display, reason string) error {
	var b strings.Builder
	if display == "" {
		b.WriteString("Cannot register: " + reason + "\n")
	} else {
		b.WriteString("Cannot register with " + display + ": " + reason + "\n")
	}
	b.WriteString("No entry was saved. Nothing was installed or changed.\n\n")
	b.WriteString(manualSetup(p))
	b.WriteString(manualRemoval(p.host))
	b.WriteString(duplicateWarning)
	_, _ = fmt.Fprint(deps.Stderr, b.String())
	return ErrNotRegistered
}

// stop reports a problem found while the host's settings were in play.
func stop(deps Deps, spec hostSpec, p plan, reason string, observed *state) error {
	var b strings.Builder
	b.WriteString("Registration with " + spec.display + " stopped: " + reason + "\n")
	if observed != nil {
		b.WriteString("Observed entry state: " + observed.String() + ". Nothing was retried or rolled back.\n")
	}
	b.WriteString("\n")
	b.WriteString(manualSetup(p))
	b.WriteString(manualRemoval(p.host))
	b.WriteString(duplicateWarning)
	_, _ = fmt.Fprint(deps.Stderr, b.String())
	return ErrNotRegistered
}

// conflict stops on a different or disabled entry and shows recovery steps.
func conflict(deps Deps, spec hostSpec, p plan, got state) error {
	var b strings.Builder
	switch got {
	case stateDisabled:
		b.WriteString(spec.display + " has a disabled \"" + ServerName + "\" entry.\n")
	default:
		b.WriteString(spec.display + " already has a \"" + ServerName + "\" entry whose command, arguments, environment or source differs from this registration.\n")
	}
	b.WriteString("Nothing was changed. An entry is never replaced or removed automatically, and its settings are not printed.\n\n")
	b.WriteString("To keep it, do nothing. To replace it:\n")
	b.WriteString("  1. Inspect the entry in " + spec.display + ".\n")
	b.WriteString("  2. Run `" + removalCommand(p.host) + "`.\n")
	b.WriteString("  3. Run this command again.\n")
	b.WriteString("Restart " + spec.display + " afterwards and verify the effective entry. Removal leaves other sources, models and preferences intact.\n\n")
	b.WriteString("This registration would save:\n")
	b.WriteString(manualSetup(p))
	b.WriteString(duplicateWarning)
	_, _ = fmt.Fprint(deps.Stderr, b.String())
	return ErrNotRegistered
}

// guided prints the Oh My Pi fragment on stdout and the pending status and
// instructions on stderr. It never writes the profile or runs omp.
func guided(p plan, deps Deps) error {
	if err := writeFragment(deps.Stdout, p); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("Oh My Pi registration is pending: the JSON object on stdout is not saved anywhere yet.\n")
	b.WriteString("Supported Oh My Pi versions: 19.8.2 through 19.x. This command did not run omp or change any profile.\n\n")
	b.WriteString("To finish:\n")
	b.WriteString("  1. Open the active profile's mcp.json. The default is ~/.omp/agent/mcp.json.\n")
	b.WriteString("     A named profile uses ~/.omp/profiles/<name>/agent/mcp.json. Profile overrides apply.\n")
	b.WriteString("  2. Merge only the \"" + ServerName + "\" entry into its mcpServers object. Preserve its siblings.\n")
	b.WriteString("     If an identical entry is already there, leave it alone. If a different one is, stop and decide first.\n")
	b.WriteString("  3. Restart that profile and run `/mcp test " + ServerName + "` interactively.\n\n")
	b.WriteString(manualRemoval(HostOMP))
	b.WriteString(duplicateWarning)
	_, _ = fmt.Fprint(deps.Stderr, b.String())
	return nil
}
