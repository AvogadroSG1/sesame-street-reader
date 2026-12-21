package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
)

// platform is one MCPB Bundle target. The names mirror scripts/mcpb.
type platform struct {
	Name       string
	BundleFile string
	Exe        string // under server/
	UV         string // under server/uv/
}

var platforms = map[string]platform{
	"darwin-arm64":  {Name: "darwin-arm64", BundleFile: "sesame-street-reader_darwin_arm64.mcpb", Exe: "sesame-street-reader", UV: "uv"},
	"windows-amd64": {Name: "windows-amd64", BundleFile: "sesame-street-reader_windows_amd64.mcpb", Exe: "sesame-street-reader.exe", UV: "uv.exe"},
}

func lookupPlatform(name string) (platform, error) {
	p, ok := platforms[name]
	if !ok {
		return platform{}, fmt.Errorf("%w: --platform must be darwin-arm64 or windows-amd64, got %q", errUsage, name)
	}
	return p, nil
}

// GateOptions describe one pre-publication gate run.
type GateOptions struct {
	Platform string
	Bundle   string
	// Version is the release version X.Y.Z, without a leading v.
	Version string
	Workdir string
	// SetupTimeout bounds the real model download and the repair.
	SetupTimeout time.Duration
	// BaseEnv defaults to the current environment.
	BaseEnv []string
	// ExtraEnv is added last. Tests use it to steer a stand-in executable.
	ExtraEnv []string
}

// GateResult is what a passing gate records beside the bundle. verify-tested
// reads it, so only bytes that passed can publish.
type GateResult struct {
	Platform string `json:"platform"`
	Bundle   string `json:"bundle"`
	SHA256   string `json:"sha256"`
	Version  string `json:"version"`
	Setup    string `json:"setup"`
	Repair   string `json:"repair"`
	Metrics  int    `json:"metrics"`
}

func gateResultPath(bundle string) string { return bundle + ".gate.json" }

type gateError struct {
	platform, phase string
	err             error
}

func (e *gateError) Error() string { return fmt.Sprintf("gate %s: %s: %v", e.platform, e.phase, e.err) }
func (e *gateError) Unwrap() error { return e.err }

// Gate unpacks the bundle and does what a user does on the target OS: real model
// setup through the manifest command, then a manual repair of the same Sidecar
// root with the returned repair command. Both finish with all thirteen metrics
// ok. Nothing but the bundle's own bundled uv is on PATH. A failure returns an
// error and writes no result.
func Gate(ctx context.Context, opts GateOptions) (GateResult, error) {
	p, err := lookupPlatform(opts.Platform)
	if err != nil {
		return GateResult{}, err
	}
	fail := func(phase string, err error) (GateResult, error) {
		return GateResult{}, &gateError{platform: p.Name, phase: phase, err: err}
	}
	if opts.SetupTimeout == 0 {
		opts.SetupTimeout = 90 * time.Minute
	}
	_ = os.Remove(gateResultPath(opts.Bundle))

	data, err := os.ReadFile(opts.Bundle)
	if err != nil {
		return fail("bundle", err)
	}
	if filepath.Base(opts.Bundle) != p.BundleFile {
		return fail("bundle", fmt.Errorf("%s is not named %s", opts.Bundle, p.BundleFile))
	}
	sum, err := checkChecksumFile(data, opts.Bundle)
	if err != nil {
		return fail("bundle", err)
	}

	unpacked := filepath.Join(opts.Workdir, "unpacked")
	if err := os.RemoveAll(unpacked); err != nil {
		return fail("unpack", err)
	}
	if err := unpackBundle(data, unpacked); err != nil {
		return fail("unpack", err)
	}
	if _, err := os.Stat(filepath.Join(unpacked, "server", "uv", p.UV)); err != nil {
		return fail("bundle", fmt.Errorf("the bundle holds no server/uv/%s: %w", p.UV, err))
	}
	command, args, err := launchFromManifest(unpacked)
	if err != nil {
		return fail("manifest", err)
	}

	base := opts.BaseEnv
	if base == nil {
		base = os.Environ()
	}
	home := filepath.Join(opts.Workdir, "home")
	env, root := isolatedEnv(base, runtime.GOOS, home)
	env = append(env, opts.ExtraEnv...)
	if err := os.MkdirAll(home, 0o755); err != nil {
		return fail("setup", err)
	}
	if found := findOnPath(envValue(env, "PATH"), uvFileName(runtime.GOOS)); found != "" {
		return fail("setup", fmt.Errorf("uv is on PATH at %s, so a pass would not prove the bundled uv", found))
	}
	work := filepath.Join(opts.Workdir, "cwd")
	if err := os.MkdirAll(work, 0o755); err != nil {
		return fail("setup", err)
	}
	probe := func(mode string, require bool, wait time.Duration) Outcome {
		return Probe(ctx, ProbeOptions{
			Channel: "bundle-" + p.Name, Exe: command, Args: args, Dir: work,
			Env:         append(append([]string(nil), env...), "SESAME_MCP_AUTO_INSTALL="+mode),
			WantVersion: opts.Version, RequireMetrics: require, WaitReady: wait, CallTimeout: opts.SetupTimeout,
		})
	}

	// Setup: consent granted, the detached installer downloads the models.
	setup := probe("always", true, opts.SetupTimeout)
	if !setup.OK() {
		return fail("setup", errors.New(setup.String()))
	}

	// Damage the environment, so that the manual repair has work to do.
	if err := os.RemoveAll(filepath.Join(root, "sidecar", ".venv")); err != nil {
		return fail("repair", fmt.Errorf("remove the Sidecar environment: %w", err))
	}
	broken := probe("never", false, 0)
	if !broken.OK() {
		return fail("repair", errors.New(broken.String()))
	}
	if broken.MetricsOK == len(metricKeys) || broken.Setup.Stage == "ready" {
		return fail("repair", fmt.Errorf("damage had no effect: stage %q with %d metrics ok after the Sidecar environment was deleted", broken.Setup.Stage, broken.MetricsOK))
	}
	if broken.Setup.RepairCommand == "" {
		return fail("repair", fmt.Errorf("the measurement reported stage %q and no repair_command", broken.Setup.Stage))
	}

	// Repair: the copyable command, in the platform shell, in the same root.
	repairCtx, cancel := context.WithTimeout(ctx, opts.SetupTimeout)
	defer cancel()
	if out, err := runShell(repairCtx, runtime.GOOS, broken.Setup.RepairCommand, env, work); err != nil {
		return fail("repair", fmt.Errorf("repair_command failed: %w\n%s", err, tail(out, 2000)))
	}
	fixed := probe("never", true, 0)
	if !fixed.OK() {
		return fail("repair", fmt.Errorf("after the manual repair: %s", fixed.String()))
	}

	result := GateResult{
		Platform: p.Name, Bundle: p.BundleFile, SHA256: sum, Version: opts.Version,
		Setup: "pass", Repair: "pass", Metrics: fixed.MetricsOK,
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fail("result", err)
	}
	if err := os.WriteFile(gateResultPath(opts.Bundle), append(encoded, '\n'), 0o644); err != nil {
		return fail("result", err)
	}
	return result, nil
}

// uvFileName is the uv file a platform's bundle carries.
func uvFileName(goos string) string {
	if goos == "windows" {
		return "uv.exe"
	}
	return "uv"
}

// isolatedEnv is the environment of a user with nothing on PATH that holds uv: a
// fresh home, a fresh data directory and no SESAME_* or UV_* inheritance. It
// returns the Sidecar root the executable will use.
func isolatedEnv(base []string, goos, home string) ([]string, string) {
	fold := func(key string) string {
		if goos == "windows" {
			return strings.ToUpper(key)
		}
		return key
	}
	drop := map[string]bool{}
	for _, key := range []string{"HOME", "USERPROFILE", "XDG_DATA_HOME", "XDG_CONFIG_HOME", "XDG_RUNTIME_DIR", "XDG_CACHE_HOME", "LOCALAPPDATA", "APPDATA", "PATH"} {
		drop[fold(key)] = true
	}
	var env []string
	var path string
	for _, kv := range base {
		key, value, _ := strings.Cut(kv, "=")
		switch {
		case fold(key) == "PATH":
			path = value
		case drop[fold(key)], strings.HasPrefix(fold(key), "SESAME_"), strings.HasPrefix(fold(key), "UV_"):
		default:
			env = append(env, kv)
		}
	}
	var kept []string
	for _, dir := range filepath.SplitList(path) {
		if dir != "" && findOnPath(dir, uvFileName(goos)) == "" {
			kept = append(kept, dir)
		}
	}
	env = append(env,
		"PATH="+strings.Join(kept, string(os.PathListSeparator)),
		"HOME="+home, "USERPROFILE="+home,
		"XDG_DATA_HOME="+filepath.Join(home, "data"), "XDG_CONFIG_HOME="+filepath.Join(home, "config"),
		"LOCALAPPDATA="+filepath.Join(home, "AppData", "Local"), "APPDATA="+filepath.Join(home, "AppData", "Roaming"),
		// Run the Sidecar over stdio, so a daemon warmed by one phase cannot
		// answer for a repaired environment.
		"SESAME_SIDECAR_NO_DAEMON=1",
	)
	// The root is the one the server computes from this very environment, so an
	// absolute XDG_DATA_HOME wins over LOCALAPPDATA on Windows too.
	root := syntaxsidecar.UserRootFor(goos,
		func(key string) string { return envValue(env, key) },
		func() (string, error) { return home, nil })
	return env, root
}

// findOnPath returns the first directory entry in a PATH list that holds name.
func findOnPath(pathList, name string) string {
	for _, dir := range filepath.SplitList(pathList) {
		if dir == "" {
			continue
		}
		candidate := filepath.Join(dir, name)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	return ""
}

func envValue(env []string, key string) string {
	for i := len(env) - 1; i >= 0; i-- {
		if v, ok := strings.CutPrefix(env[i], key+"="); ok {
			return v
		}
	}
	return ""
}

// runShell runs a copyable command in the platform shell, as a user pastes it.
func runShell(ctx context.Context, goos, command string, env []string, dir string) (string, error) {
	var cmd *exec.Cmd
	if goos == "windows" {
		cmd = exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", command) //nolint:gosec // the repair command under test
	} else {
		cmd = exec.CommandContext(ctx, "/bin/sh", "-c", command) //nolint:gosec // the repair command under test
	}
	cmd.Env, cmd.Dir = env, dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func tail(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return "..." + s[len(s)-n:]
	}
	return s
}

// launchFromManifest reads the unpacked manifest and returns the command and
// arguments a host spawns with both folder lists empty. A placeholder that is
// left over would reach the executable, so it is an error.
func launchFromManifest(dir string) (string, []string, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return "", nil, err
	}
	var m struct {
		Server struct {
			MCPConfig struct {
				Command string   `json:"command"`
				Args    []string `json:"args"`
			} `json:"mcp_config"`
		} `json:"server"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", nil, fmt.Errorf("manifest.json: %w", err)
	}
	cfg := m.Server.MCPConfig
	if !strings.HasPrefix(cfg.Command, "${__dirname}/") || len(cfg.Args) == 0 || cfg.Args[0] != "mcp" {
		return "", nil, fmt.Errorf("manifest.json: mcp_config is %q %q, want ${__dirname}/... with mcp as its first argument", cfg.Command, cfg.Args)
	}
	command := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(cfg.Command, "${__dirname}/")))
	var args []string
	for _, arg := range cfg.Args {
		if arg == "${user_config.read_only}" || arg == "${user_config.writable}" {
			continue // an empty list expands to no arguments
		}
		if strings.Contains(arg, "${") {
			return "", nil, fmt.Errorf("manifest.json: argument %q holds a placeholder this gate cannot expand", arg)
		}
		args = append(args, arg)
	}
	return command, args, nil
}

// unpackBundle extracts data into dir the way an MCPB host does, keeping each
// entry's file mode. An entry that would land outside dir is an error.
func unpackBundle(data []byte, dir string) error {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, f := range zr.File {
		name := f.Name
		if strings.Contains(name, `\`) || strings.HasPrefix(name, "/") || hasDotDot(name) {
			return fmt.Errorf("entry %q escapes the bundle directory", name)
		}
		if f.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("entry %q is a symbolic link", name)
		}
		target := filepath.Join(dir, filepath.FromSlash(name))
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		body, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			return err
		}
		if err := os.WriteFile(target, body, f.Mode().Perm()); err != nil {
			return err
		}
	}
	return nil
}

func hasDotDot(name string) bool {
	for _, part := range strings.Split(name, "/") {
		if part == ".." {
			return true
		}
	}
	return false
}

var sha256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// checkChecksumFile compares data with its sha256sum companion and returns the
// hash. The companion must be one line, "<hex>  <name>".
func checkChecksumFile(data []byte, bundle string) (string, error) {
	sumPath := bundle + ".sha256"
	raw, err := os.ReadFile(sumPath)
	if err != nil {
		return "", fmt.Errorf("sha256 file: %w", err)
	}
	line := strings.TrimSuffix(strings.TrimSuffix(string(raw), "\n"), "\r")
	hash, name, ok := strings.Cut(line, "  ")
	if !ok || strings.ContainsAny(line, "\r\n") || !sha256Pattern.MatchString(hash) || name != filepath.Base(bundle) {
		return "", fmt.Errorf("sha256 file %s: want one line %q", sumPath, "<sha256>  "+filepath.Base(bundle))
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != hash {
		return "", fmt.Errorf("sha256 mismatch: %s hashes to %s but %s names %s", bundle, got, sumPath, hash)
	}
	return hash, nil
}
