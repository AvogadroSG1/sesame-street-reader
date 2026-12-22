package hostreg_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostreg"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostreg/hosttest"
)

func TestMain(m *testing.M) {
	code := m.Run()
	hosttest.Cleanup()
	os.Exit(code)
}

const secretMarker = "fakehost-secret-token-7741"

// rig is one isolated user: a home, a PATH holding fake hosts and a binary that
// stands for the running sesame-street-reader.
type rig struct {
	t       *testing.T
	home    string
	bin     string
	regDir  string
	exe     string
	log     string
	vars    map[string]string
	stdout  bytes.Buffer
	stderr  bytes.Buffer
	options hostreg.Options
}

func newRig(t *testing.T, hosts ...string) *rig {
	t.Helper()
	root := t.TempDir()
	r := &rig{t: t, home: filepath.Join(root, "home"), bin: filepath.Join(root, "bin"), regDir: filepath.Join(root, "project")}
	for _, dir := range []string{r.home, r.bin, r.regDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, host := range hosts {
		if _, err := hosttest.Install(r.bin, host); err != nil {
			t.Fatal(err)
		}
	}
	name := "sesame-street-reader"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	r.exe = filepath.Join(root, "install", name)
	writeExecutable(t, r.exe)
	r.log = filepath.Join(root, "fakehost.log")
	r.vars = map[string]string{
		"PATH":                    r.bin,
		"HOME":                    r.home,
		"USERPROFILE":             r.home,
		"LOCALAPPDATA":            filepath.Join(r.home, "AppData", "Local"),
		"XDG_CACHE_HOME":          filepath.Join(r.home, ".cache"),
		"FAKEHOST_LOG":            r.log,
		"SYSTEMROOT":              os.Getenv("SYSTEMROOT"),
		"SESAME_MCP_AUTO_INSTALL": "always", // the shell says otherwise; registration must ignore it
	}
	r.options = hostreg.Options{Executable: r.exe}
	return r
}

func writeExecutable(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("binary"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func (r *rig) deps() hostreg.Deps {
	return hostreg.Deps{
		Env:      hostenv.New(r.regDir, r.vars),
		Running:  r.exe,
		StartDir: r.regDir,
		Stdout:   &r.stdout,
		Stderr:   &r.stderr,
	}
}

func (r *rig) run(host string) error {
	r.t.Helper()
	r.options.Host = host
	return hostreg.Run(context.Background(), r.options, r.deps())
}

// calls returns the argv of every fake host call, in order.
func (r *rig) calls() [][]string {
	r.t.Helper()
	data, err := os.ReadFile(r.log)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		r.t.Fatal(err)
	}
	var out [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var argv []string
		if err := json.Unmarshal([]byte(line), &argv); err != nil {
			r.t.Fatalf("bad log line %q: %v", line, err)
		}
		out = append(out, argv)
	}
	return out
}

func (r *rig) adds() [][]string {
	var adds [][]string
	for _, call := range r.calls() {
		if len(call) >= 2 && call[0] == "mcp" && call[1] == "add" && !contains(call, "--help") {
			adds = append(adds, call)
		}
	}
	return adds
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func (r *rig) codexFile() string { return filepath.Join(r.home, ".codex", "config.toml") }
func (r *rig) piFile() string    { return filepath.Join(r.home, ".pi", "agent", "mcp.json") }

func (r *rig) plant(path, content string) {
	r.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *rig) read(path string) string {
	r.t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		r.t.Fatal(err)
	}
	return string(data)
}

// wantArgs is the saved argument list for the default registration directory.
func (r *rig) wantArgs() []string { return []string{"mcp", "--read-only", r.regDir} }

// tomlString and the fixtures below build host settings as literals, so the
// expected state never comes from the code under test.
func tomlString(s string) string { b, _ := json.Marshal(s); return string(b) }

func tomlArray(items []string) string {
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = tomlString(item)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func (r *rig) codexEntry(command string, args []string, mode string, extra string) string {
	return "[mcp_servers.sesame-street-reader]\ncommand = " + tomlString(command) + "\nargs = " + tomlArray(args) +
		"\n" + extra + "\n[mcp_servers.sesame-street-reader.env]\nSESAME_MCP_AUTO_INSTALL = " + tomlString(mode) + "\n"
}

func (r *rig) piEntry(command string, args []string, mode string, extra string) string {
	argv, _ := json.Marshal(args)
	cmd, _ := json.Marshal(command)
	return `{"mcpServers":{"other":{"command":"x"},"sesame-street-reader":{"command":` + string(cmd) +
		`,"args":` + string(argv) + `,"env":{"SESAME_MCP_AUTO_INSTALL":"` + mode + `"}` + extra + `}}}`
}

// Entry states for Codex and Pi, decision 16 "Automatic registration" 1-4.
func TestRegisterEntryStates(t *testing.T) {
	for _, host := range []string{"codex", "pi"} {
		settings := func(r *rig) string {
			if host == "codex" {
				return r.codexFile()
			}
			return r.piFile()
		}
		saved := func(r *rig, command string, args []string, mode, extra string) string {
			if host == "codex" {
				return r.codexEntry(command, args, mode, extra)
			}
			return r.piEntry(command, args, mode, extra)
		}
		disabledExtra := map[string]string{"codex": "enabled = false", "pi": `,"enabled":false`}[host]

		t.Run(host+" absent entry is added with the exact host command", func(t *testing.T) {
			r := newRig(t, host)
			if err := r.run(host); err != nil {
				t.Fatalf("Run: %v\nstderr: %s", err, r.stderr.String())
			}
			wantAdd := append([]string{"mcp", "add", "sesame-street-reader", "--env", "SESAME_MCP_AUTO_INSTALL=ask", "--", r.exe}, r.wantArgs()...)
			if adds := r.adds(); !reflect.DeepEqual(adds, [][]string{wantAdd}) {
				t.Fatalf("add calls = %q, want exactly %q", adds, wantAdd)
			}
			if !strings.Contains(r.stdout.String(), "Registered") {
				t.Errorf("stdout = %q, want a Registered line", r.stdout.String())
			}
			if strings.Contains(r.stdout.String()+r.stderr.String(), "always") {
				t.Errorf("the shell's consent mode leaked into the output")
			}
		})

		t.Run(host+" identical entry succeeds without a write", func(t *testing.T) {
			r := newRig(t, host)
			r.plant(settings(r), saved(r, r.exe, r.wantArgs(), "ask", ""))
			if err := r.run(host); err != nil {
				t.Fatalf("Run: %v\nstderr: %s", err, r.stderr.String())
			}
			if adds := r.adds(); len(adds) != 0 {
				t.Fatalf("an identical entry caused a write: %q", adds)
			}
			if !strings.Contains(r.stdout.String(), "already has an identical") {
				t.Errorf("stdout = %q", r.stdout.String())
			}
		})

		for _, tc := range []struct {
			name, command, mode, extra string
			args                       []string
		}{
			{"different command", "/elsewhere/sesame-street-reader", "ask", "", nil},
			{"different consent mode", "", "never", "", nil},
			{"different folder arguments", "", "ask", "", []string{"mcp", "--writable", "/other"}},
			{"disabled", "", "ask", disabledExtra, nil},
		} {
			t.Run(host+" "+tc.name+" stops with recovery steps and no write", func(t *testing.T) {
				r := newRig(t, host)
				command, args := tc.command, tc.args
				if command == "" {
					command = r.exe
				}
				if args == nil {
					args = r.wantArgs()
				}
				body := saved(r, command, args, tc.mode, tc.extra)
				r.plant(settings(r), body)
				err := r.run(host)
				if !errors.Is(err, hostreg.ErrNotRegistered) {
					t.Fatalf("Run = %v, want ErrNotRegistered", err)
				}
				if adds := r.adds(); len(adds) != 0 {
					t.Fatalf("a conflict caused a write: %q", adds)
				}
				if got := r.read(settings(r)); got != body {
					t.Errorf("the settings changed:\n%s", got)
				}
				for _, want := range []string{host + " mcp remove sesame-street-reader", "Nothing was changed"} {
					if !strings.Contains(r.stderr.String(), want) {
						t.Errorf("stderr lacks %q:\n%s", want, r.stderr.String())
					}
				}
				if r.stdout.Len() != 0 {
					t.Errorf("stdout = %q, want empty on a conflict", r.stdout.String())
				}
			})
		}
	}
}

func TestRegisterCodexEffectiveEntryFromAnotherSourceIsAConflict(t *testing.T) {
	r := newRig(t, "codex")
	r.vars["FAKEHOST_EXTRA_LIST"] = `[{"name":"sesame-street-reader","enabled":true,"transport":{"type":"stdio","command":"/project/override","args":[]}}]`
	if err := r.run("codex"); !errors.Is(err, hostreg.ErrNotRegistered) {
		t.Fatalf("Run = %v, want ErrNotRegistered", err)
	}
	if adds := r.adds(); len(adds) != 0 {
		t.Fatalf("wrote despite an effective entry elsewhere: %q", adds)
	}
}

func TestRegisterHonoursHostSettingsLocations(t *testing.T) {
	r := newRig(t, "codex", "pi")
	codexHome := filepath.Join(t.TempDir(), "codex home")
	piDir := filepath.Join(t.TempDir(), "pi dir")
	r.vars["CODEX_HOME"], r.vars["PI_CODING_AGENT_DIR"] = codexHome, piDir
	r.plant(filepath.Join(codexHome, "config.toml"), r.codexEntry(r.exe, r.wantArgs(), "ask", ""))
	r.plant(filepath.Join(piDir, "mcp.json"), r.piEntry(r.exe, r.wantArgs(), "ask", ""))
	for _, host := range []string{"codex", "pi"} {
		if err := r.run(host); err != nil {
			t.Fatalf("%s: %v\n%s", host, err, r.stderr.String())
		}
	}
	if adds := r.adds(); len(adds) != 0 {
		t.Fatalf("settings in the override locations were not found: %q", adds)
	}
}

func TestRegisterFallsBackToManualSteps(t *testing.T) {
	for _, tc := range []struct {
		name  string
		host  string
		setup func(r *rig)
		want  string
	}{
		{"codex missing from PATH", "codex", func(r *rig) {}, "not on PATH"},
		{"pi missing from PATH", "pi", func(r *rig) {}, "not on PATH"},
		{"codex too old", "codex", func(r *rig) { r.vars["FAKEHOST_VERSION"] = "codex-cli 0.178.9" }, "not supported"},
		{"codex too new", "codex", func(r *rig) { r.vars["FAKEHOST_VERSION"] = "codex-cli 0.180.0" }, "not supported"},
		{"codex prerelease", "codex", func(r *rig) { r.vars["FAKEHOST_VERSION"] = "codex-cli 0.179.0-alpha.3" }, "not supported"},
		{"pi too old", "pi", func(r *rig) { r.vars["FAKEHOST_VERSION"] = "1.9.9" }, "not supported"},
		{"pi next major", "pi", func(r *rig) { r.vars["FAKEHOST_VERSION"] = "2.0.0" }, "not supported"},
		{"unreadable version", "pi", func(r *rig) { r.vars["FAKEHOST_VERSION"] = "banana" }, "not supported"},
		{"host without --env", "codex", func(r *rig) { r.vars["FAKEHOST_NO_ENV_FLAG"] = "1" }, "does not offer --env"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, tc.host)
			if strings.Contains(tc.name, "missing") {
				if err := os.Remove(filepath.Join(r.bin, tc.host+exeSuffix())); err != nil {
					t.Fatal(err)
				}
			}
			tc.setup(r)
			if err := r.run(tc.host); !errors.Is(err, hostreg.ErrNotRegistered) {
				t.Fatalf("Run = %v, want ErrNotRegistered", err)
			}
			stderr := r.stderr.String()
			for _, want := range []string{tc.want, "Manual setup", "command: " + r.exe, `["mcp","--read-only",` + jsonString(r.regDir) + `]`,
				"SESAME_MCP_AUTO_INSTALL=ask", tc.host + " mcp remove sesame-street-reader", "No entry was saved"} {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr lacks %q:\n%s", want, stderr)
				}
			}
			if r.stdout.Len() != 0 || strings.Contains(stderr, "Registered") {
				t.Errorf("a fallback claimed success: stdout=%q", r.stdout.String())
			}
			if adds := r.adds(); len(adds) != 0 {
				t.Errorf("a fallback wrote: %q", adds)
			}
		})
	}
}

func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

func jsonString(s string) string { b, _ := json.Marshal(s); return string(b) }

func TestRegisterWithoutAVerifiedExecutableExplainsHowToFindOne(t *testing.T) {
	r := newRig(t, "codex")
	r.options.Executable = "" // a source build: no channel claims it
	err := r.run("codex")
	if !errors.Is(err, hostreg.ErrNotRegistered) {
		t.Fatalf("Run = %v, want ErrNotRegistered", err)
	}
	for _, want := range []string{"--executable", "Manual setup", "Find it with"} {
		if !strings.Contains(r.stderr.String(), want) {
			t.Errorf("stderr lacks %q:\n%s", want, r.stderr.String())
		}
	}
	if len(r.calls()) != 0 {
		t.Errorf("host was run without a verified executable: %q", r.calls())
	}
}

func TestRegisterRejectsAnExecutableThatIsNotTheRunningBinary(t *testing.T) {
	r := newRig(t, "codex")
	other := filepath.Join(t.TempDir(), "other"+exeSuffix())
	writeExecutable(t, other)
	r.options.Executable = other
	err := r.run("codex")
	if !errors.Is(err, hostreg.ErrUsage) || !strings.Contains(err.Error(), "is not the running sesame-street-reader binary") {
		t.Fatalf("Run = %v, want a usage error naming the identity check", err)
	}
	if len(r.calls()) != 0 {
		t.Errorf("host ran: %q", r.calls())
	}
}

func TestRegisterSavesTheChosenModeAndFolders(t *testing.T) {
	r := newRig(t, "pi")
	spaced := filepath.Join(t.TempDir(), "Team Docs")
	notes := filepath.Join(t.TempDir(), "notes")
	project := filepath.Join(t.TempDir(), "project")
	for _, d := range []string{spaced, notes, project} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	r.options.AutoInstall, r.options.AutoInstallGiven = "never", true
	r.options.Folders = grants.Folders{ReadOnly: []string{spaced, notes}, Writable: []string{project}}
	r.options.ReadOnlyGiven, r.options.WritableGiven = true, true
	if err := r.run("pi"); err != nil {
		t.Fatalf("Run: %v\n%s", err, r.stderr.String())
	}
	want := []string{"mcp", "add", "sesame-street-reader", "--env", "SESAME_MCP_AUTO_INSTALL=never", "--", r.exe,
		"mcp", "--read-only", spaced, notes, "--writable", project}
	if adds := r.adds(); !reflect.DeepEqual(adds, [][]string{want}) {
		t.Fatalf("add = %q, want %q", adds, want)
	}
}

func TestRegisterRejectsBadInputsBeforeRunningAnything(t *testing.T) {
	home := func(r *rig) { r.regDir = r.home }
	root := func(r *rig) { r.regDir = string(filepath.Separator) }
	if runtime.GOOS == "windows" {
		root = func(r *rig) { r.regDir = filepath.VolumeName(os.TempDir()) + `\` }
	}
	for _, tc := range []struct {
		name  string
		setup func(r *rig)
		want  string
	}{
		{"unknown host", func(r *rig) { r.options.Host = "vim" }, "unknown host"},
		{"home directory as the implicit grant", home, "home directory"},
		{"filesystem root as the implicit grant", root, "filesystem root"},
		{"empty read-only group", func(r *rig) { r.options.ReadOnlyGiven = true }, "--read-only has no folder"},
		{"empty writable group beside a full one", func(r *rig) {
			r.options.ReadOnlyGiven, r.options.WritableGiven = true, true
			r.options.Folders.ReadOnly = []string{r.regDir}
		}, "--writable has no folder"},
		{"relative folder", func(r *rig) {
			r.options.ReadOnlyGiven, r.options.Folders.ReadOnly = true, []string{"docs"}
		}, "not an absolute path"},
		{"missing folder", func(r *rig) {
			r.options.WritableGiven, r.options.Folders.Writable = true, []string{filepath.Join(r.regDir, "missing")}
		}, "cannot be used"},
		{"unresolved placeholder", func(r *rig) {
			r.options.ReadOnlyGiven, r.options.Folders.ReadOnly = true, []string{"${user_config.read_only}"}
		}, "placeholder"},
		{"bad consent mode", func(r *rig) { r.options.AutoInstall, r.options.AutoInstallGiven = "sometimes", true }, "ask, always or never"},
		{"empty consent mode", func(r *rig) { r.options.AutoInstallGiven = true }, "ask, always or never"},
		{"relative executable", func(r *rig) { r.options.Executable = "bin/sesame-street-reader" }, "not an absolute path"},
		{"writable-anywhere with read-only", func(r *rig) {
			r.options.Folders.WritableAnywhere = true
			r.options.ReadOnlyGiven, r.options.Folders.ReadOnly = true, []string{r.regDir}
		}, "--writable-anywhere cannot be combined with --read-only or --writable"},
		{"writable-anywhere with empty writable", func(r *rig) {
			r.options.Folders.WritableAnywhere = true
			r.options.WritableGiven = true
		}, "--writable-anywhere cannot be combined with --read-only or --writable"},
		{"writable-anywhere with programmatic read-only", func(r *rig) {
			r.options.Folders.WritableAnywhere = true
			r.options.Folders.ReadOnly = []string{r.regDir}
		}, "--writable-anywhere cannot be combined with --read-only or --writable"},
		{"writable-anywhere with programmatic writable", func(r *rig) {
			r.options.Folders.WritableAnywhere = true
			r.options.Folders.Writable = []string{r.regDir}
		}, "--writable-anywhere cannot be combined with --read-only or --writable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, "codex")
			r.options.Host = "codex"
			tc.setup(r)
			err := hostreg.Run(context.Background(), r.options, r.deps())
			if !errors.Is(err, hostreg.ErrUsage) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Run = %v, want a usage error containing %q", err, tc.want)
			}
			if len(r.calls()) != 0 || r.stdout.Len() != 0 {
				t.Errorf("something ran: calls=%q stdout=%q", r.calls(), r.stdout.String())
			}
		})
	}
}

func TestRegisterRejectsImplicitHomeThroughALink(t *testing.T) {
	r := newRig(t, "codex")
	link := filepath.Join(t.TempDir(), "homelink")
	if err := os.Symlink(r.home, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	r.regDir = link
	r.options.Host = "codex"
	err := hostreg.Run(context.Background(), r.options, r.deps())
	if !errors.Is(err, hostreg.ErrUsage) || !strings.Contains(err.Error(), "home directory") {
		t.Fatalf("Run = %v, want the home directory rejected through an alias", err)
	}
}

func TestRegisterAllowsAnExplicitHomeFolder(t *testing.T) {
	r := newRig(t, "pi")
	r.options.ReadOnlyGiven, r.options.Folders.ReadOnly = true, []string{r.home}
	if err := r.run("pi"); err != nil {
		t.Fatalf("an explicit home grant must be allowed: %v\n%s", err, r.stderr.String())
	}
}

func TestRegisterWritableAnywhereAcrossHostsAndConflicts(t *testing.T) {
	fsRoot := string(filepath.Separator)
	if runtime.GOOS == "windows" {
		fsRoot = filepath.VolumeName(os.TempDir()) + `\`
	}

	for _, host := range []string{"codex", "pi"} {
		t.Run(host+" saves --writable-anywhere even from HOME or root", func(t *testing.T) {
			for _, dirKind := range []string{"home", "root"} {
				r := newRig(t, host)
				if dirKind == "home" {
					r.regDir = r.home
				} else {
					r.regDir = fsRoot
				}
				r.options.Folders = grants.Folders{WritableAnywhere: true}
				if err := r.run(host); err != nil {
					t.Fatalf("%s (%s): Run: %v\n%s", host, dirKind, err, r.stderr.String())
				}
				want := []string{"mcp", "add", "sesame-street-reader", "--env", "SESAME_MCP_AUTO_INSTALL=ask", "--", r.exe, "mcp", "--writable-anywhere"}
				if adds := r.adds(); !reflect.DeepEqual(adds, [][]string{want}) {
					t.Fatalf("%s (%s): add = %q, want %q", host, dirKind, adds, want)
				}
			}
		})

		t.Run(host+" identical --writable-anywhere is unchanged and conflicts with --read-only", func(t *testing.T) {
			settings := func(r *rig) string {
				if host == "codex" {
					return r.codexFile()
				}
				return r.piFile()
			}
			saved := func(r *rig, args []string) string {
				if host == "codex" {
					return r.codexEntry(r.exe, args, "ask", "")
				}
				return r.piEntry(r.exe, args, "ask", "")
			}

			// Identical --writable-anywhere entry reports unchanged.
			r := newRig(t, host)
			r.plant(settings(r), saved(r, []string{"mcp", "--writable-anywhere"}))
			r.options.Folders = grants.Folders{WritableAnywhere: true}
			if err := r.run(host); err != nil {
				t.Fatalf("identical: %v\n%s", err, r.stderr.String())
			}
			if len(r.adds()) != 0 || !strings.Contains(r.stdout.String(), "already has an identical") {
				t.Errorf("identical: adds=%q stdout=%q", r.adds(), r.stdout.String())
			}

			// Existing --read-only conflicts with --writable-anywhere.
			r2 := newRig(t, host)
			r2.plant(settings(r2), saved(r2, r2.wantArgs()))
			r2.options.Folders = grants.Folders{WritableAnywhere: true}
			if err := r2.run(host); !errors.Is(err, hostreg.ErrNotRegistered) || len(r2.adds()) != 0 {
				t.Errorf("read-only -> anywhere: err=%v adds=%q, want ErrNotRegistered and no write", err, r2.adds())
			}

			// Existing --writable-anywhere conflicts with --read-only.
			r3 := newRig(t, host)
			r3.plant(settings(r3), saved(r3, []string{"mcp", "--writable-anywhere"}))
			if err := r3.run(host); !errors.Is(err, hostreg.ErrNotRegistered) || len(r3.adds()) != 0 {
				t.Errorf("anywhere -> read-only: err=%v adds=%q, want ErrNotRegistered and no write", err, r3.adds())
			}
		})
	}

	t.Run("omp prints --writable-anywhere fragment", func(t *testing.T) {
		r := newRig(t)
		r.regDir = r.home
		r.options.Folders = grants.Folders{WritableAnywhere: true}
		if err := r.run("omp"); err != nil {
			t.Fatalf("Run: %v", err)
		}
		var got map[string]any
		if err := json.Unmarshal(r.stdout.Bytes(), &got); err != nil {
			t.Fatalf("stdout is not JSON: %v\n%s", err, r.stdout.String())
		}
		want := map[string]any{"mcpServers": map[string]any{"sesame-street-reader": map[string]any{
			"type": "stdio", "command": r.exe,
			"args": []any{"mcp", "--writable-anywhere"},
			"env":  map[string]any{"SESAME_MCP_AUTO_INSTALL": "ask"},
		}}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("fragment = %v, want %v", got, want)
		}
	})

	t.Run("ignores shell SESAME_MCP_WRITABLE_ANYWHERE", func(t *testing.T) {
		r := newRig(t, "pi")
		r.vars[grants.WritableAnywhereEnv] = "true"
		if err := r.run("pi"); err != nil {
			t.Fatalf("Run: %v\n%s", err, r.stderr.String())
		}
		want := append([]string{"mcp", "add", "sesame-street-reader", "--env", "SESAME_MCP_AUTO_INSTALL=ask", "--", r.exe}, r.wantArgs()...)
		if adds := r.adds(); !reflect.DeepEqual(adds, [][]string{want}) {
			t.Fatalf("shell env leaked into registration: adds = %q, want %q", adds, want)
		}
	})
}

// Decision 16 "Guided Oh My Pi setup".
func TestRegisterOhMyPiPrintsOneJSONObject(t *testing.T) {
	r := newRig(t) // no host command is installed: omp is never run
	writable := filepath.Join(t.TempDir(), "Team Drafts")
	if err := os.MkdirAll(writable, 0o755); err != nil {
		t.Fatal(err)
	}
	r.options.WritableGiven, r.options.Folders.Writable = true, []string{writable}
	if err := r.run("omp"); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var got map[string]any
	dec := json.NewDecoder(strings.NewReader(r.stdout.String()))
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, r.stdout.String())
	}
	if dec.More() {
		t.Fatalf("stdout holds more than one JSON value:\n%s", r.stdout.String())
	}
	want := map[string]any{"mcpServers": map[string]any{"sesame-street-reader": map[string]any{
		"type": "stdio", "command": r.exe,
		"args": []any{"mcp", "--writable", writable},
		"env":  map[string]any{"SESAME_MCP_AUTO_INSTALL": "ask"},
	}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fragment = %v, want %v", got, want)
	}
	for _, want := range []string{"pending", "mcp.json", "~/.omp/agent/mcp.json", "~/.omp/profiles/<name>/agent/mcp.json",
		"/mcp test sesame-street-reader", "/mcp remove sesame-street-reader --scope user", "Preserve its siblings"} {
		if !strings.Contains(r.stderr.String(), want) {
			t.Errorf("stderr lacks %q:\n%s", want, r.stderr.String())
		}
	}
	if len(r.calls()) != 0 {
		t.Errorf("omp registration ran a host: %q", r.calls())
	}
}

func TestRegisterOhMyPiWithoutAVerifiedExecutablePrintsNoFragment(t *testing.T) {
	r := newRig(t)
	r.options.Executable = ""
	if err := r.run("omp"); !errors.Is(err, hostreg.ErrNotRegistered) {
		t.Fatalf("Run = %v, want ErrNotRegistered", err)
	}
	if r.stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty", r.stdout.String())
	}
}

// A read-back or add failure reports the observed state and never retries.
func TestRegisterReportsHostFailuresAndReadBackMismatches(t *testing.T) {
	for _, tc := range []struct {
		name         string
		switchName   string
		wantObserved string
	}{
		{"host add fails", "FAKEHOST_ADD_FAIL", "absent"},
		{"host reports success but saves nothing", "FAKEHOST_ADD_NOOP", "absent"},
		{"host saves something else", "FAKEHOST_ADD_DIFFERENT", "different"},
	} {
		for _, host := range []string{"codex", "pi"} {
			t.Run(host+" "+tc.name, func(t *testing.T) {
				r := newRig(t, host)
				r.vars[tc.switchName] = "1"
				if err := r.run(host); !errors.Is(err, hostreg.ErrNotRegistered) {
					t.Fatalf("Run = %v, want ErrNotRegistered", err)
				}
				if adds := r.adds(); len(adds) != 1 {
					t.Errorf("add ran %d times, want exactly once (no retry)", len(adds))
				}
				if !strings.Contains(r.stderr.String(), "Observed entry state: "+tc.wantObserved) {
					t.Errorf("stderr lacks the observed state %q:\n%s", tc.wantObserved, r.stderr.String())
				}
				if strings.Contains(r.stdout.String(), "Registered") {
					t.Errorf("claimed success: %q", r.stdout.String())
				}
				if strings.Contains(r.stdout.String()+r.stderr.String(), secretMarker) {
					t.Errorf("host output leaked")
				}
				if strings.Contains(r.stderr.String(), "mcp remove sesame-street-reader") == false {
					t.Errorf("no removal steps")
				}
			})
		}
	}
}

func TestRegisterStopsOnUnreadableSettingsWithoutEchoingThem(t *testing.T) {
	r := newRig(t, "codex", "pi")
	r.plant(r.codexFile(), "api_key = \""+secretMarker+"\"\n[broken")
	r.plant(r.piFile(), `{"mcpServers": {"token": "`+secretMarker+`"`)
	for _, host := range []string{"codex", "pi"} {
		if err := r.run(host); !errors.Is(err, hostreg.ErrNotRegistered) {
			t.Fatalf("%s: Run = %v, want ErrNotRegistered", host, err)
		}
	}
	if adds := r.adds(); len(adds) != 0 {
		t.Errorf("wrote over unreadable settings: %q", adds)
	}
	if strings.Contains(r.stderr.String()+r.stdout.String(), secretMarker) {
		t.Errorf("settings content was echoed:\n%s", r.stderr.String())
	}
}

// Decision 16: recheck immediately before adding, and apply the same rules.
func TestRegisterRechecksBeforeAdding(t *testing.T) {
	for _, host := range []string{"codex", "pi"} {
		t.Run(host, func(t *testing.T) {
			r := newRig(t, host)
			deps := r.deps()
			deps.AfterInspect = func() {
				if host == "codex" {
					r.plant(r.codexFile(), r.codexEntry("/someone/else", []string{"mcp"}, "ask", ""))
				} else {
					r.plant(r.piFile(), r.piEntry("/someone/else", []string{"mcp"}, "ask", ""))
				}
			}
			r.options.Host = host
			err := hostreg.Run(context.Background(), r.options, deps)
			if !errors.Is(err, hostreg.ErrNotRegistered) {
				t.Fatalf("Run = %v, want ErrNotRegistered", err)
			}
			if adds := r.adds(); len(adds) != 0 {
				t.Fatalf("added over an entry that appeared after the first check: %q", adds)
			}
		})
	}
}

// Decision 16: serialize runs for the same user and host.
func TestRegisterRunsAreSerialized(t *testing.T) {
	for _, host := range []string{"codex", "pi"} {
		t.Run(host, func(t *testing.T) {
			r := newRig(t, host)
			r.vars["FAKEHOST_ADD_DELAY_MS"] = "400"
			var wg sync.WaitGroup
			errs := make([]error, 2)
			outs := make([]bytes.Buffer, 2)
			for i := range errs {
				wg.Add(1)
				go func() {
					defer wg.Done()
					deps := r.deps()
					deps.Stdout, deps.Stderr = &outs[i], &bytes.Buffer{}
					opts := r.options
					opts.Host = host
					errs[i] = hostreg.Run(context.Background(), opts, deps)
				}()
			}
			wg.Wait()
			for i, err := range errs {
				if err != nil {
					t.Errorf("run %d: %v", i, err)
				}
			}
			if adds := r.adds(); len(adds) != 1 {
				t.Fatalf("%d adds for two concurrent runs, want exactly 1", len(adds))
			}
			joined := outs[0].String() + outs[1].String()
			if !strings.Contains(joined, "Registered") || !strings.Contains(joined, "already has an identical") {
				t.Errorf("want one Registered and one already-identical outcome, got:\n%s", joined)
			}
		})
	}
}

func TestParseArgs(t *testing.T) {
	opts, help, err := hostreg.ParseArgs([]string{"--host", "pi", "--auto-install", "never", "--executable", "/x/y",
		"--read-only", "/Team Docs", "/notes", "--writable", "/project"})
	if err != nil || help {
		t.Fatalf("err=%v help=%v", err, help)
	}
	want := hostreg.Options{Host: "pi", AutoInstall: "never", AutoInstallGiven: true, Executable: "/x/y",
		Folders:       grants.Folders{ReadOnly: []string{"/Team Docs", "/notes"}, Writable: []string{"/project"}},
		ReadOnlyGiven: true, WritableGiven: true}
	if !reflect.DeepEqual(opts, want) {
		t.Errorf("opts = %+v, want %+v", opts, want)
	}
	for _, bad := range [][]string{{"--bogus"}, {"--host=pi"}, {"--host"}, {"--host", "pi", "--host", "codex"}, {"stray"}} {
		if _, _, err := hostreg.ParseArgs(bad); !errors.Is(err, hostreg.ErrUsage) {
			t.Errorf("%q: err = %v, want ErrUsage", bad, err)
		}
	}
	if _, help, _ := hostreg.ParseArgs([]string{"--host", "--bogus", "-h"}); !help {
		t.Errorf("-h must win")
	}
}
