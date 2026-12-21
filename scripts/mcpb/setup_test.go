package main

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
)

// hostLayout is the bundle layout for the OS running the test. Linux has no
// bundle: it borrows the macOS layout, because both look for server/uv/uv.
func hostLayout() platform {
	if runtime.GOOS == "windows" {
		return platforms["windows-amd64"]
	}
	return platforms["darwin-arm64"]
}

// unpackBundle extracts data into dir the way an MCPB host does, keeping each
// entry's file mode.
func unpackBundle(t *testing.T, data []byte, dir string) {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		body := readZipFile(t, f)
		path := filepath.Join(dir, filepath.FromSlash(f.Name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, body, f.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}
}

// bareEnvironment is a launch environment with nothing on PATH: no CLI, no uv.
// The fake uv logs to logPath and creates the venv Python that `uv sync` would.
func bareEnvironment(home, logPath string) []string {
	env := []string{
		"PATH=",
		"HOME=" + home,
		"USERPROFILE=" + home,
		"LOCALAPPDATA=" + filepath.Join(home, "AppData"),
		"SSR_FAKE_UV_LOG=" + logPath,
		"SSR_FAKE_UV_CREATE_VENV=1",
	}
	// A Windows process needs its system directory and temp folder.
	for _, name := range []string{"SystemRoot", "SYSTEMROOT", "TEMP", "TMP", "TMPDIR"} {
		if value, ok := os.LookupEnv(name); ok {
			env = append(env, name+"="+value)
		}
	}
	return env
}

func runWith(t *testing.T, env []string, exe string, args ...string) (string, string, error) {
	t.Helper()
	cmd := exec.Command(exe, args...) //nolint:gosec // the bundled executable under test
	cmd.Env = env
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	return out.String(), errOut.String(), err
}

// Setup is what the MCP server launches after consent. Repair is the copyable
// `sidecar install` command. Both run the bundled executable with nothing on
// PATH, so both can only succeed through the uv bundled beside it. Models are
// never downloaded: the stand-in uv records its calls and creates a Python that
// accepts the prefetch script.
func TestControlledSetupAndRepairNeedNeitherACLINorUVOnPath(t *testing.T) {
	layout := hostLayout()
	exeBin := crossBuild(t, runtime.GOOS, runtime.GOARCH, ".")
	uvBin := crossBuild(t, runtime.GOOS, runtime.GOARCH, fakeUVPackage)
	repo := repoRoot(t)

	in := bundleInputs{
		exe: readBytes(t, exeBin), uv: readBytes(t, uvBin),
		licences: map[string][]byte{"LICENSE-MIT": []byte("mit"), "LICENSE-APACHE": []byte("apache")},
		license:  readBytes(t, filepath.Join(repo, "LICENSE")), notice: readBytes(t, filepath.Join(repo, "NOTICE")),
	}
	m := buildManifest(layout, "1.2.3")
	var err error
	if in.manifest, err = m.marshal(); err != nil {
		t.Fatal(err)
	}
	data, err := buildBundle(layout, in)
	if err != nil {
		t.Fatal(err)
	}
	bundleDir := t.TempDir()
	unpackBundle(t, data, bundleDir)

	// The host spawns the manifest's command with the expanded arguments.
	command := strings.ReplaceAll(m.Server.MCPConfig.Command, "${__dirname}", filepath.ToSlash(bundleDir))
	command = filepath.FromSlash(command)
	argv := expandMCPBVariables(m.Server.MCPConfig.Args, hostVariables(t, m, nil))
	if diff := cmp.Diff([]string{"mcp", "--read-only", "--writable"}, argv); diff != "" {
		t.Fatalf("launch arguments (-want +got):\n%s", diff)
	}
	if _, _, err := grants.ParseArgs(argv[1:]); err != nil {
		t.Fatalf("mcp rejected the bundle's launch arguments: %v", err)
	}
	if want := filepath.Join(bundleDir, "server", layout.Exe); command != want {
		t.Fatalf("command = %q, want %q", command, want)
	}

	root := filepath.Join(t.TempDir(), "data")
	home := t.TempDir()
	logPath := filepath.Join(t.TempDir(), "uv.log")
	env := bareEnvironment(home, logPath)

	// Setup: the detached installer the MCP server starts.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := sidecarsetup.LaunchDetached(ctx, sidecarsetup.Spec{Executable: command, Root: root, Env: env}); err != nil {
		t.Fatalf("launch setup: %v", err)
	}
	waitForReady(t, root)
	syncLine := "sync --locked --no-dev --project " + filepath.Join(root, "sidecar")
	if lines := readLog(t, logPath); !containsLine(lines, syncLine) {
		t.Fatalf("setup never ran the bundled uv: log %q, want a line %q", lines, syncLine)
	}

	// Repair: the manual command, from the same executable.
	before := len(readLog(t, logPath))
	stdout, stderr, err := runWith(t, env, command, "sidecar", "install", "--dir", root)
	if err != nil || !strings.Contains(stdout, "Installed sidecar:") {
		t.Fatalf("repair failed: %v\nstdout: %s\nstderr: %s", err, stdout, stderr)
	}
	if after := len(readLog(t, logPath)); after <= before {
		t.Fatalf("repair did not run the bundled uv: %d log lines before and after", after)
	}

	// Without the bundled uv the same launch fails, so the successes above came
	// from the bundle and not from PATH.
	if err := os.Remove(filepath.Join(bundleDir, "server", "uv", layout.UV)); err != nil {
		t.Fatal(err)
	}
	_, stderr, err = runWith(t, env, command, "sidecar", "install", "--dir", root)
	if err == nil || !strings.Contains(stderr, "uv is not on PATH") {
		t.Fatalf("repair without a uv: err = %v, stderr = %q, want uv is not on PATH", err, stderr)
	}
}

func waitForReady(t *testing.T, root string) {
	t.Helper()
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		snap, err := sidecarsetup.Status(root)
		if err == nil && snap.Present {
			switch snap.Outcome {
			case sidecarsetup.OutcomeReady:
				return
			case sidecarsetup.OutcomeFailed:
				t.Fatalf("setup failed: %s\ninstall log:\n%s", snap.Error, readBytes(t, filepath.Join(root, sidecarsetup.LogFile)))
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	logData, _ := os.ReadFile(filepath.Join(root, sidecarsetup.LogFile))
	t.Fatalf("setup did not finish in time; install log:\n%s", logData)
}

func readLog(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func containsLine(lines []string, want string) bool {
	for _, line := range lines {
		if strings.TrimRight(line, "\r") == want {
			return true
		}
	}
	return false
}
