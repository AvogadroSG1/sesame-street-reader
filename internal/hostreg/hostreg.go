// Package hostreg registers the MCP server with a host, only when the user asks.
// `mcp register --host <name>` saves one per-user stdio entry named
// sesame-street-reader through the host's own command line (Codex and Pi), or
// prints one mergeable JSON object (Oh My Pi). It never edits host settings
// itself, never replaces or removes an entry, and never starts model setup.
package hostreg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

// ServerName is the name of the entry saved in every host.
const ServerName = "sesame-street-reader"

// ConsentVariable is the environment variable that carries the consent mode.
const ConsentVariable = "SESAME_MCP_AUTO_INSTALL"

// Host names accepted by --host.
const (
	HostCodex = "codex"
	HostPi    = "pi"
	HostOMP   = "omp"
)

var (
	// ErrNotRegistered means the run ended without a saved or matching entry.
	// The reason and the recovery steps were already written to stderr.
	ErrNotRegistered = errors.New("registration did not complete")

	// ErrUsage marks an invalid argument. Nothing was run or written.
	ErrUsage = errors.New("usage")
)

func usagef(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrUsage, fmt.Sprintf(format, args...))
}

// UsageMessage returns err's text without the ErrUsage marker.
func UsageMessage(err error) string {
	return strings.TrimPrefix(err.Error(), ErrUsage.Error()+": ")
}

// Options are the parsed arguments of `mcp register`.
type Options struct {
	Host string
	// AutoInstall is the consent mode. AutoInstallGiven says whether the flag
	// appeared, because an empty value given explicitly is invalid.
	AutoInstall      string
	AutoInstallGiven bool
	Executable       string
	Folders          grants.Folders
	// ReadOnlyGiven and WritableGiven say whether the marker appeared, even with
	// no folder after it.
	ReadOnlyGiven bool
	WritableGiven bool
}

// ParseArgs reads the arguments of `mcp register`. help is true for -h or
// --help. Every problem is an ErrUsage error.
func ParseArgs(args []string) (opts Options, help bool, err error) {
	launch, help, err := grants.ParseWithValues(args, "--host", "--auto-install", "--executable")
	if err != nil {
		return Options{}, false, fmt.Errorf("%w: %v", ErrUsage, err)
	}
	if help {
		return Options{}, true, nil
	}
	_, modeGiven := launch.Values["--auto-install"]
	return Options{
		Host:             launch.Values["--host"],
		AutoInstall:      launch.Values["--auto-install"],
		AutoInstallGiven: modeGiven,
		Executable:       launch.Values["--executable"],
		Folders:          launch.Folders,
		ReadOnlyGiven:    launch.ReadOnlyGiven,
		WritableGiven:    launch.WritableGiven,
	}, false, nil
}

// Deps are everything a run reads from outside. Tests inject every field.
type Deps struct {
	// Env is the environment: PATH to find host commands, HOME and the host
	// settings variables. Host commands run with it.
	Env hostenv.Env
	// Running is the path of the running binary, as os.Executable reports it.
	Running string
	// StartDir is the registration directory.
	StartDir string
	// Stdout and Stderr receive status. Only the Oh My Pi fragment goes to
	// Stdout as JSON; every other message in that mode goes to Stderr.
	Stdout io.Writer
	Stderr io.Writer
	// AfterInspect, when set, runs after the first look at the host's settings
	// and before the recheck that precedes an add. It is a test seam for a
	// concurrent edit.
	AfterInspect func()
}

// plan is a validated registration.
type plan struct {
	host    string
	mode    string
	command string
	args    []string
}

func (p plan) entry() entry {
	return entry{Command: p.command, Args: p.args, Env: map[string]string{ConsentVariable: p.mode}}
}

var validModes = map[string]bool{"ask": true, "always": true, "never": true}

// Run registers the server with the host in opts. A usage problem returns an
// ErrUsage error before anything runs. When the run ends without a saved or
// matching entry, it writes the reason and the manual steps to Stderr and
// returns ErrNotRegistered.
func Run(ctx context.Context, opts Options, deps Deps) error {
	p, err := validate(opts, deps)
	if err != nil {
		return err
	}
	return execute(ctx, p, opts, deps)
}

// validate checks everything that needs no host: the host name, the mode and
// the folder groups. The executable is resolved later, so an ambiguous install
// can still print manual steps.
func validate(opts Options, deps Deps) (plan, error) {
	switch opts.Host {
	case HostCodex, HostPi, HostOMP:
	case "":
		return plan{}, usagef("--host is required: codex, pi or omp")
	default:
		return plan{}, usagef("unknown host %q: use codex, pi or omp", opts.Host)
	}
	mode := opts.AutoInstall
	if !opts.AutoInstallGiven {
		mode = "ask"
	}
	if !validModes[mode] {
		return plan{}, usagef("--auto-install %q is not valid: use ask, always or never", mode)
	}
	if opts.Executable != "" && !filepath.IsAbs(opts.Executable) {
		return plan{}, usagef("--executable %q is not an absolute path", opts.Executable)
	}
	folders, err := registrationFolders(opts, deps)
	if err != nil {
		return plan{}, err
	}
	return plan{host: opts.Host, mode: mode, args: append([]string{"mcp"}, folders.Args()...)}, nil
}

func registrationFolders(opts Options, deps Deps) (grants.Folders, error) {
	if opts.Folders.WritableAnywhere {
		if opts.ReadOnlyGiven || opts.WritableGiven {
			return grants.Folders{}, usagef("%s cannot be combined with %s or %s", grants.WritableAnywhereFlag, grants.ReadOnlyFlag, grants.WritableFlag)
		}
		folders := grants.Folders{WritableAnywhere: true}
		set, err := grants.New(deps.StartDir, folders)
		if err != nil {
			return grants.Folders{}, usagef("%v", err)
		}
		set.Close()
		return folders, nil
	}
	for _, group := range []struct {
		flag  string
		given bool
		paths []string
	}{
		{grants.ReadOnlyFlag, opts.ReadOnlyGiven, opts.Folders.ReadOnly},
		{grants.WritableFlag, opts.WritableGiven, opts.Folders.Writable},
	} {
		if group.given && len(group.paths) == 0 {
			return grants.Folders{}, usagef("%s has no folder: name at least one absolute folder after it, or leave the flag out", group.flag)
		}
	}
	folders := grants.Folders{}
	if !opts.ReadOnlyGiven && !opts.WritableGiven {
		start := filepath.Clean(deps.StartDir)
		if err := rejectBroadDefault(start, deps.Env); err != nil {
			return grants.Folders{}, err
		}
		folders.ReadOnly = []string{start}
	} else {
		for _, path := range opts.Folders.ReadOnly {
			clean, err := cleanFolder(path)
			if err != nil {
				return grants.Folders{}, err
			}
			folders.ReadOnly = append(folders.ReadOnly, clean)
		}
		for _, path := range opts.Folders.Writable {
			clean, err := cleanFolder(path)
			if err != nil {
				return grants.Folders{}, err
			}
			folders.Writable = append(folders.Writable, clean)
		}
	}
	set, err := grants.New(deps.StartDir, folders)
	if err != nil {
		return grants.Folders{}, usagef("%v", err)
	}
	// The set only validated the launch arguments; release its folders now.
	set.Close()
	return folders, nil
}

// cleanFolder cleans an absolute path and leaves anything else for the grant
// check to reject with its own wording. The folder is checked as given, before
// cleaning: a link followed by `..` names another directory than the cleaned
// path does, and the saved argument must name the folder the user meant.
func cleanFolder(path string) (string, error) {
	if !filepath.IsAbs(path) || strings.Contains(path, "${") {
		return path, nil
	}
	clean := filepath.Clean(path)
	if clean == path {
		return clean, nil
	}
	given, givenErr := os.Stat(path)
	cleaned, cleanedErr := os.Stat(clean)
	if givenErr != nil || cleanedErr != nil || !os.SameFile(given, cleaned) {
		return "", usagef("the folder %q names a different directory once its \"..\" or repeated separators are simplified, or cannot be checked: pass the real absolute path", path)
	}
	return clean, nil
}

// rejectBroadDefault refuses to save the home directory or a filesystem root as
// the implicit read-only grant, including through a link.
func rejectBroadDefault(dir string, env hostenv.Env) error {
	const hint = "pass --read-only or --writable with an explicit folder"
	for _, spelling := range []string{dir, resolved(dir)} {
		if filepath.Dir(spelling) == spelling {
			return usagef("the registration directory %q is a filesystem root, and no folder flag was given: %s", dir, hint)
		}
	}
	home, err := env.UserHomeDir()
	if err != nil || home == "" {
		return nil
	}
	homeInfo, homeErr := os.Stat(home)
	dirInfo, dirErr := os.Stat(dir)
	if homeErr == nil && dirErr == nil && os.SameFile(homeInfo, dirInfo) {
		return usagef("the registration directory %q is your home directory, and no folder flag was given: %s", dir, hint)
	}
	return nil
}

func resolved(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return path
}

// fragment is the Oh My Pi entry, in the key order of the decision.
type fragment struct {
	MCPServers map[string]fragmentServer `json:"mcpServers"`
}

type fragmentServer struct {
	Type    string            `json:"type"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
}

func writeFragment(w io.Writer, p plan) error {
	var sb strings.Builder
	enc := json.NewEncoder(&sb)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err := enc.Encode(fragment{MCPServers: map[string]fragmentServer{
		ServerName: {Type: "stdio", Command: p.command, Args: p.args, Env: map[string]string{ConsentVariable: p.mode}},
	}})
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, sb.String())
	return err
}
