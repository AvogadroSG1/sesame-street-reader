package hostreg

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

// entry is the stdio server a host holds under ServerName.
type entry struct {
	Command string
	Args    []string
	Env     map[string]string
}

func (e entry) equal(other entry) bool {
	return e.Command == other.Command &&
		reflect.DeepEqual(append([]string{}, e.Args...), append([]string{}, other.Args...)) &&
		reflect.DeepEqual(nonNil(e.Env), nonNil(other.Env))
}

func nonNil(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
}

// state is what the host's settings hold under ServerName.
type state int

const (
	stateAbsent state = iota
	stateIdentical
	stateDifferent
	stateDisabled
	// stateUnknown is never inspected. It reports a state that could not be read.
	stateUnknown
)

func (s state) String() string {
	return [...]string{"absent", "identical", "different", "disabled", "unknown"}[s]
}

// hostSpec is what differs between the two hosts that have a command line.
type hostSpec struct {
	name     string
	display  string
	version  func(major, minor, patch int) bool
	versions string
	// helpChecks are the commands whose help must name a flag or command.
	helpChecks []helpCheck
	inspect    func(context.Context, *runner, entry) (state, error)
}

type helpCheck struct {
	args []string
	want string
}

func specFor(host string) hostSpec {
	if host == HostCodex {
		return hostSpec{
			name: HostCodex, display: "Codex", versions: "0.179.x",
			version: func(major, minor, _ int) bool { return major == 0 && minor == 179 },
			helpChecks: []helpCheck{
				{[]string{"mcp", "add", "--help"}, "--env"},
				{[]string{"mcp", "list", "--help"}, "--json"},
			},
			inspect: inspectCodex,
		}
	}
	return hostSpec{
		name: HostPi, display: "Pi", versions: "1.10.0 through 1.x",
		version: func(major, minor, _ int) bool { return major == 1 && minor >= 10 },
		helpChecks: []helpCheck{
			{[]string{"mcp", "add", "--help"}, "--env"},
		},
		inspect: inspectPi,
	}
}

// runner runs host commands with the injected environment and reads the host's
// settings files through it.
type runner struct {
	env     hostenv.Env
	command string // absolute path of the host command
}

const commandTimeout = 60 * time.Second

// run executes the host command. Output is captured and never printed, since it
// may carry secrets.
func (r *runner) run(ctx context.Context, args ...string) (stdout string, err error) {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.command, args...)
	cmd.Env = r.env.Environ()
	cmd.Stdin = nil
	var out bytes.Buffer
	cmd.Stdout = &limitedWriter{w: &out, left: 1 << 20}
	cmd.Stderr = io.Discard
	err = cmd.Run()
	return out.String(), err
}

type limitedWriter struct {
	w    io.Writer
	left int
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	n := len(p)
	if len(p) > l.left {
		p = p[:l.left]
	}
	l.left -= len(p)
	_, _ = l.w.Write(p)
	return n, nil
}

// lookPath finds name on the environment's PATH, with PATHEXT on Windows.
func lookPath(env hostenv.Env, name string) (string, bool) {
	exts := []string{""}
	if filepath.Ext(name) == "" && isWindows() {
		pathext := env.Getenv("PATHEXT")
		if pathext == "" {
			pathext = ".COM;.EXE;.BAT;.CMD"
		}
		exts = nil
		for _, ext := range strings.Split(strings.ToLower(pathext), ";") {
			if ext != "" {
				exts = append(exts, ext)
			}
		}
	}
	for _, dir := range filepath.SplitList(env.Getenv("PATH")) {
		if dir == "" {
			continue
		}
		for _, ext := range exts {
			candidate := filepath.Join(dir, name+ext)
			info, err := os.Stat(candidate)
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			if !isWindows() && info.Mode().Perm()&0o111 == 0 {
				continue
			}
			return candidate, true
		}
	}
	return "", false
}

var versionPattern = regexp.MustCompile(`(\d+)\.(\d+)\.(\d+)(-[0-9A-Za-z.]+)?`)

// parseVersion reads the first version in text. A prerelease is not a stable
// version.
func parseVersion(text string) (major, minor, patch int, stable bool) {
	m := versionPattern.FindStringSubmatch(text)
	if m == nil {
		return 0, 0, 0, false
	}
	major, _ = strconv.Atoi(m[1])
	minor, _ = strconv.Atoi(m[2])
	patch, _ = strconv.Atoi(m[3])
	return major, minor, patch, m[4] == ""
}

// execute resolves the executable, then registers by the host's route.
func execute(ctx context.Context, p plan, opts Options, deps Deps) error {
	command, execErr := ResolveExecutable(deps.Running, opts.Executable)
	if execErr != nil {
		if opts.Executable != "" {
			return usagef("%v", execErr)
		}
		return fail(deps, p, "", execErr.Error()+". Pass --executable with the absolute path of the sesame-street-reader you want the host to start.")
	}
	p.command = command

	if p.host == HostOMP {
		return guided(p, deps)
	}

	spec := specFor(p.host)
	path, found := lookPath(deps.Env, p.host)
	if !found {
		return fail(deps, p, spec.display, fmt.Sprintf("the %s command is not on PATH.", p.host))
	}
	r := &runner{env: deps.Env, command: path}
	if reason := checkHost(ctx, spec, r); reason != "" {
		return fail(deps, p, spec.display, reason)
	}

	release, err := acquire(ctx, deps.Env, p.host)
	if err != nil {
		return fail(deps, p, spec.display, fmt.Sprintf("another registration for %s is running or its lock cannot be taken (%v).", spec.display, err))
	}
	defer release()
	return register(ctx, spec, p, r, deps)
}

// checkHost returns why the host cannot be driven automatically, or "".
func checkHost(ctx context.Context, spec hostSpec, r *runner) string {
	out, err := r.run(ctx, "--version")
	if err != nil {
		return fmt.Sprintf("%s --version failed, so its version is unknown. Supported: %s.", spec.name, spec.versions)
	}
	major, minor, patch, stable := parseVersion(out)
	if !stable || !spec.version(major, minor, patch) {
		return fmt.Sprintf("this %s version is not supported. Supported: %s.", spec.display, spec.versions)
	}
	for _, check := range spec.helpChecks {
		help, err := r.run(ctx, check.args...)
		if err != nil || !strings.Contains(help, check.want) {
			return fmt.Sprintf("`%s %s` does not offer %s, so this %s version is not compatible.",
				spec.name, strings.Join(check.args, " "), check.want, spec.display)
		}
	}
	return ""
}

// register runs the check, recheck, add and read-back sequence under the lock.
func register(ctx context.Context, spec hostSpec, p plan, r *runner, deps Deps) error {
	want := p.entry()
	got, err := inspectAgainst(ctx, spec, r, want)
	if err != nil {
		return stop(deps, spec, p, fmt.Sprintf("%s settings could not be read safely (%v).", spec.display, err), nil)
	}
	if got == stateAbsent {
		// Decision 16: look again immediately before adding, so an entry that
		// appeared since the first look is never overwritten.
		if deps.AfterInspect != nil {
			deps.AfterInspect()
		}
		got, err = inspectAgainst(ctx, spec, r, want)
		if err != nil {
			return stop(deps, spec, p, fmt.Sprintf("%s settings could not be read safely (%v).", spec.display, err), nil)
		}
	}
	switch got {
	case stateIdentical:
		_, _ = fmt.Fprintf(deps.Stdout, "%s already has an identical %q entry. Nothing was changed.\n", spec.display, ServerName)
		_, _ = fmt.Fprint(deps.Stderr, duplicateWarning)
		return nil
	case stateDifferent, stateDisabled:
		return conflict(deps, spec, p, got)
	}

	if _, err := r.run(ctx, addArgs(p)...); err != nil {
		observed, readErr := inspectAgainst(ctx, spec, r, want)
		if readErr != nil {
			observed = stateUnknown
		}
		return stop(deps, spec, p, fmt.Sprintf("`%s mcp add` failed (%v). Its output is withheld because it may hold secrets.", spec.name, exitText(err)), &observed)
	}
	observed, err := inspectAgainst(ctx, spec, r, want)
	if err != nil {
		return stop(deps, spec, p, fmt.Sprintf("the saved %s entry could not be read back (%v).", spec.display, err), nil)
	}
	if observed != stateIdentical {
		return stop(deps, spec, p, fmt.Sprintf("the saved %s entry does not match what was requested.", spec.display), &observed)
	}
	_, _ = fmt.Fprintf(deps.Stdout, "Registered %q with %s: %s %s\n", ServerName, spec.display, p.command, strings.Join(p.args, " "))
	_, _ = fmt.Fprintf(deps.Stdout, "Consent mode: %s. Restart %s to load it.\n", p.mode, spec.display)
	_, _ = fmt.Fprint(deps.Stderr, duplicateWarning)
	return nil
}

func exitText(err error) string {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return fmt.Sprintf("exit status %d", exit.ExitCode())
	}
	return "the command could not run"
}

func addArgs(p plan) []string {
	args := []string{"mcp", "add", ServerName, "--env", ConsentVariable + "=" + p.mode, "--", p.command}
	return append(args, p.args...)
}

func inspectAgainst(ctx context.Context, spec hostSpec, r *runner, want entry) (state, error) {
	return spec.inspect(ctx, r, want)
}

// sameEntry compares a saved entry with the wanted one. A host may add the
// explicit default type or enabled flag; anything else makes it different.
func sameEntry(raw map[string]any, want entry, allowed ...string) (state, error) {
	for key := range raw {
		ok := key == "command" || key == "args" || key == "env"
		for _, a := range allowed {
			ok = ok || key == a
		}
		if !ok {
			return stateDifferent, nil
		}
	}
	if v, has := raw["enabled"]; has {
		if on, isBool := v.(bool); !isBool {
			return stateDifferent, nil
		} else if !on {
			return stateDisabled, nil
		}
	}
	if v, has := raw["disabled"]; has {
		if off, isBool := v.(bool); !isBool {
			return stateDifferent, nil
		} else if off {
			return stateDisabled, nil
		}
	}
	if v, has := raw["type"]; has && v != "stdio" {
		return stateDifferent, nil
	}
	got := entry{Env: map[string]string{}}
	got.Command, _ = raw["command"].(string)
	if list, ok := raw["args"].([]any); ok {
		for _, a := range list {
			s, isString := a.(string)
			if !isString {
				return stateDifferent, nil
			}
			got.Args = append(got.Args, s)
		}
	} else if _, has := raw["args"]; has {
		return stateDifferent, nil
	}
	if env, ok := raw["env"].(map[string]any); ok {
		for k, v := range env {
			s, isString := v.(string)
			if !isString {
				return stateDifferent, nil
			}
			got.Env[k] = s
		}
	} else if _, has := raw["env"]; has {
		return stateDifferent, nil
	}
	if got.equal(want) {
		return stateIdentical, nil
	}
	return stateDifferent, nil
}

// codexConfigPath is $CODEX_HOME/config.toml, or ~/.codex/config.toml.
func codexConfigPath(env hostenv.Env) (string, error) {
	if dir := env.Getenv("CODEX_HOME"); dir != "" {
		return env.Path(filepath.Join(dir, "config.toml")), nil
	}
	home, err := env.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".codex", "config.toml"), nil
}

// piConfigPath is $PI_CODING_AGENT_DIR/mcp.json, or ~/.pi/agent/mcp.json.
func piConfigPath(env hostenv.Env) (string, error) {
	if dir := env.Getenv("PI_CODING_AGENT_DIR"); dir != "" {
		return env.Path(filepath.Join(dir, "mcp.json")), nil
	}
	home, err := env.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".pi", "agent", "mcp.json"), nil
}

// readSettings reads a settings file. A missing file is empty.
func readSettings(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.New("the file is not readable")
	}
	return data, nil
}

// inspectCodex reads the user entry from config.toml, then compares it with the
// effective entry that `codex mcp list --json` reports, so a project override
// or other source counts as a conflict.
func inspectCodex(ctx context.Context, r *runner, want entry) (state, error) {
	path, err := codexConfigPath(r.env)
	if err != nil {
		return 0, err
	}
	data, err := readSettings(path)
	if err != nil {
		return 0, err
	}
	var doc struct {
		Servers map[string]map[string]any `toml:"mcp_servers"`
	}
	if len(data) > 0 {
		if _, err := toml.Decode(string(data), &doc); err != nil {
			return 0, errors.New("config.toml is not valid TOML")
		}
	}
	user, inFile := doc.Servers[ServerName]
	fileState := stateAbsent
	if inFile {
		if fileState, err = sameEntry(user, want, "enabled"); err != nil {
			return 0, err
		}
	}

	out, err := r.run(ctx, "mcp", "list", "--json")
	if err != nil {
		return 0, errors.New("`codex mcp list --json` failed")
	}
	var listed []struct {
		Name      string `json:"name"`
		Enabled   *bool  `json:"enabled"`
		Transport *struct {
			Type    string   `json:"type"`
			Command string   `json:"command"`
			Args    []string `json:"args"`
			// Env is nil when the host does not report it.
			Env map[string]string `json:"env"`
		} `json:"transport"`
	}
	if err := json.Unmarshal([]byte(out), &listed); err != nil {
		return 0, errors.New("`codex mcp list --json` did not print a JSON list")
	}
	effective := false
	for _, item := range listed {
		if item.Name != ServerName {
			continue
		}
		effective = true
		if item.Enabled != nil && !*item.Enabled && fileState == stateIdentical {
			return stateDisabled, nil
		}
		if item.Transport != nil && fileState == stateIdentical &&
			(item.Transport.Command != want.Command || !reflect.DeepEqual(append([]string{}, item.Transport.Args...), append([]string{}, want.Args...))) {
			return stateDifferent, nil
		}
		if item.Transport != nil && item.Transport.Env != nil && fileState == stateIdentical &&
			!reflect.DeepEqual(nonNil(item.Transport.Env), nonNil(want.Env)) {
			return stateDifferent, nil // the effective consent mode differs
		}
	}
	switch {
	case !inFile && effective:
		return stateDifferent, nil // another source holds the name
	case inFile && !effective && fileState == stateIdentical:
		return stateDifferent, nil // the entry is saved but not effective
	}
	return fileState, nil
}

// inspectPi reads mcpServers from mcp.json. It never runs `pi mcp list`, which
// connects to the enabled servers.
func inspectPi(_ context.Context, r *runner, want entry) (state, error) {
	path, err := piConfigPath(r.env)
	if err != nil {
		return 0, err
	}
	data, err := readSettings(path)
	if err != nil {
		return 0, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return stateAbsent, nil
	}
	var doc struct {
		Servers map[string]map[string]any `json:"mcpServers"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return 0, errors.New("mcp.json is not valid JSON")
	}
	user, ok := doc.Servers[ServerName]
	if !ok {
		return stateAbsent, nil
	}
	return sameEntry(user, want, "type", "enabled", "disabled")
}
