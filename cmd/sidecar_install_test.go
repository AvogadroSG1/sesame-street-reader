package cmd

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	sidecarenv "github.com/AvogadroSG1/sesame-street-reader/sidecar"
)

type toolCall struct {
	name string
	args []string
	env  []string
}

// stubSidecarTools replaces uv lookup and tool execution. The fake uv creates
// the venv interpreter unless createPython is false. failOn names a tool whose
// run fails.
func stubSidecarTools(t *testing.T, createPython bool, failOn string) *[]toolCall {
	t.Helper()
	calls := &[]toolCall{}
	oldLook, oldRun := lookPath, runSidecarTool
	t.Cleanup(func() { lookPath, runSidecarTool = oldLook, oldRun })
	lookPath = func(string) (string, error) { return "/fake/uv", nil }
	runSidecarTool = func(_ context.Context, env []string, stderr io.Writer, name string, args ...string) error {
		*calls = append(*calls, toolCall{name: name, args: args, env: env})
		if name == failOn || filepath.Base(name) == failOn {
			return errors.New("boom")
		}
		if name == "/fake/uv" && createPython {
			python := filepath.Join(args[len(args)-1], ".venv", "bin", "python")
			if err := os.MkdirAll(filepath.Dir(python), 0o755); err != nil {
				return err
			}
			return os.WriteFile(python, nil, 0o755)
		}
		return nil
	}
	return calls
}

// executeSidecar runs a fresh sidecar command with args.
func executeSidecar(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	command := newSidecarCommand()
	var stdout, stderr bytes.Buffer
	command.SetOut(&stdout)
	command.SetErr(&stderr)
	command.SetArgs(args)
	err := command.Execute()
	return stdout.String(), stderr.String(), err
}

func envValue(env []string, key string) string {
	value := ""
	for _, entry := range env {
		if rest, ok := strings.CutPrefix(entry, key+"="); ok {
			value = rest
		}
	}
	return value
}

func setSidecarRoot(t *testing.T, root string) {
	t.Helper()
	old := sidecarRoot
	t.Cleanup(func() { sidecarRoot = old })
	sidecarRoot = root
}

func TestSidecarInstallWritesProjectAndRunsTools(t *testing.T) {
	root := t.TempDir()
	t.Setenv(sidecarModelCacheEnv, "")
	calls := stubSidecarTools(t, true, "")

	var stdout, stderr bytes.Buffer
	if err := runSidecarInstall(context.Background(), &stdout, &stderr, root); err != nil {
		t.Fatalf("runSidecarInstall: %v", err)
	}

	project := filepath.Join(root, "sidecar")
	python := filepath.Join(project, ".venv", "bin", "python")
	for _, name := range sidecarenv.Names {
		want, _ := sidecarenv.Files.ReadFile(name)
		got, err := os.ReadFile(filepath.Join(project, name))
		if err != nil || !bytes.Equal(got, want) || len(want) == 0 {
			t.Fatalf("%s was not written from the embedded copy: %v", name, err)
		}
	}
	wantCalls := []toolCall{
		{name: "/fake/uv", args: []string{"sync", "--locked", "--no-dev", "--project", project}},
		{name: python, args: []string{filepath.Join(project, "prefetch_gliner.py")}},
	}
	gotCalls := []toolCall{}
	for _, call := range *calls {
		gotCalls = append(gotCalls, toolCall{name: call.name, args: call.args})
	}
	if diff := cmp.Diff(wantCalls, gotCalls, cmp.AllowUnexported(toolCall{})); diff != "" {
		t.Fatalf("tool calls (-want +got):\n%s", diff)
	}
	env := (*calls)[0].env
	if got := envValue(env, "UV_PROJECT_ENVIRONMENT"); got != filepath.Join(project, ".venv") {
		t.Fatalf("UV_PROJECT_ENVIRONMENT = %q", got)
	}
	if got := envValue(env, "UV_PYTHON_INSTALL_DIR"); got != filepath.Join(root, "python") {
		t.Fatalf("UV_PYTHON_INSTALL_DIR = %q", got)
	}
	if got := envValue(env, sidecarModelCacheEnv); got != "" {
		t.Fatalf("an unpackaged install set %s = %q", sidecarModelCacheEnv, got)
	}
	if got, want := stdout.String(), "Installed sidecar: "+python+"\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestSidecarInstallPackagedRootKeepsModelsBesideIt(t *testing.T) {
	root := t.TempDir()
	setSidecarRoot(t, root)
	t.Setenv(sidecarModelCacheEnv, "")
	calls := stubSidecarTools(t, true, "")

	if err := runSidecarInstall(context.Background(), io.Discard, io.Discard, ""); err != nil {
		t.Fatalf("runSidecarInstall: %v", err)
	}
	for _, call := range *calls {
		if got := envValue(call.env, sidecarModelCacheEnv); got != filepath.Join(root, "models") {
			t.Fatalf("%s for %s = %q", sidecarModelCacheEnv, call.name, got)
		}
	}

	t.Setenv(sidecarModelCacheEnv, "/custom/cache")
	*calls = nil
	if err := runSidecarInstall(context.Background(), io.Discard, io.Discard, ""); err != nil {
		t.Fatalf("runSidecarInstall: %v", err)
	}
	if got := envValue((*calls)[0].env, sidecarModelCacheEnv); got != "/custom/cache" {
		t.Fatalf("a set %s was replaced with %q", sidecarModelCacheEnv, got)
	}
}

func TestSidecarInstallRoot(t *testing.T) {
	data := t.TempDir()
	t.Setenv(sidecarDataDirEnv, data)

	if got, err := sidecarInstallRoot(""); err != nil || got != filepath.Join(data, "sesame-street-reader") {
		t.Fatalf("user root = %q, %v", got, err)
	}
	setSidecarRoot(t, "/packaged/root")
	if got, err := sidecarInstallRoot(""); err != nil || got != "/packaged/root" {
		t.Fatalf("packaged root = %q, %v", got, err)
	}
	wd, _ := os.Getwd()
	if got, err := sidecarInstallRoot("rel"); err != nil || got != filepath.Join(wd, "rel") {
		t.Fatalf("--dir root = %q, %v", got, err)
	}
}

func TestSidecarInstallRootNeedsAHome(t *testing.T) {
	t.Setenv(sidecarDataDirEnv, "")
	t.Setenv("HOME", "")
	if _, err := sidecarInstallRoot(""); err == nil || !strings.Contains(err.Error(), "--dir") {
		t.Fatalf("error = %v, want one that names --dir", err)
	}
}

func TestSidecarInstallFailures(t *testing.T) {
	tests := []struct {
		name         string
		createPython bool
		failOn       string
		want         string
		wantCalls    int
	}{
		{name: "uv sync fails", createPython: true, failOn: "/fake/uv", want: "install the sidecar environment: boom", wantCalls: 1},
		{name: "no interpreter", createPython: false, want: "uv did not create the sidecar Python at ", wantCalls: 1},
		{name: "prefetch fails", createPython: true, failOn: "python", want: "download the pinned models: boom", wantCalls: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := stubSidecarTools(t, tt.createPython, tt.failOn)
			var stdout bytes.Buffer
			err := runSidecarInstall(context.Background(), &stdout, io.Discard, t.TempDir())
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.want)
			}
			if len(*calls) != tt.wantCalls || stdout.Len() != 0 {
				t.Fatalf("calls = %d, stdout = %q", len(*calls), stdout.String())
			}
		})
	}
}

func TestSidecarInstallNeedsUV(t *testing.T) {
	calls := stubSidecarTools(t, true, "")
	lookPath = func(string) (string, error) { return "", errors.New("not found") }
	root := t.TempDir()

	_, _, err := executeSidecar(t, "install", "--dir", root)
	if err == nil || !strings.Contains(err.Error(), "uv is not on PATH") {
		t.Fatalf("error = %v, want the uv hint", err)
	}
	if ExitCode(err) != exitFailure || len(*calls) != 0 {
		t.Fatalf("exit = %d, calls = %d", ExitCode(err), len(*calls))
	}
	if _, statErr := os.Stat(filepath.Join(root, "sidecar")); statErr == nil {
		t.Fatal("files were written before uv was found")
	}
}

func TestSidecarInstallCommandUsage(t *testing.T) {
	stubSidecarTools(t, true, "")
	for _, args := range [][]string{{"install", "extra"}, {"install", "--nope"}} {
		_, _, err := executeSidecar(t, args...)
		if ExitCode(err) != exitUsage {
			t.Fatalf("%v: exit = %d (%v), want %d", args, ExitCode(err), err, exitUsage)
		}
	}
	root := t.TempDir()
	stdout, _, err := executeSidecar(t, "install", "--dir", root)
	if err != nil || !strings.HasPrefix(stdout, "Installed sidecar: "+root) {
		t.Fatalf("stdout = %q, err = %v", stdout, err)
	}
}

func TestExecSidecarToolSendsOutputToStderrWithEnv(t *testing.T) {
	var stderr bytes.Buffer
	err := execSidecarTool(context.Background(), []string{"SSR_PROBE=seen"}, &stderr, "/bin/sh", "-c", "echo out-$SSR_PROBE; echo err >&2")
	if err != nil || stderr.String() != "out-seen\nerr\n" {
		t.Fatalf("stderr = %q, err = %v", stderr.String(), err)
	}
	if err := execSidecarTool(context.Background(), nil, io.Discard, "/bin/sh", "-c", "exit 3"); err == nil {
		t.Fatal("a failing tool returned no error")
	}
}

func TestResolveSidecarPythonUsesPackagedSidecarAndItsModels(t *testing.T) {
	root, data := t.TempDir(), t.TempDir()
	setSidecarRoot(t, root)
	t.Setenv(sidecarPythonEnv, "")
	t.Setenv(sidecarDataDirEnv, data)
	t.Setenv(sidecarModelCacheEnv, "")
	user := filepath.Join(data, "sesame-street-reader", "sidecar", ".venv", "bin", "python")
	packaged := filepath.Join(root, "sidecar", ".venv", "bin", "python")
	for _, python := range []string{user, packaged} {
		if err := os.MkdirAll(filepath.Dir(python), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(user, nil, 0o755); err != nil {
		t.Fatal(err)
	}

	if got := resolveSidecarPython(); got != user {
		t.Fatalf("without a packaged sidecar: %q, want %q", got, user)
	}
	if got := os.Getenv(sidecarModelCacheEnv); got != "" {
		t.Fatalf("the user sidecar set %s = %q", sidecarModelCacheEnv, got)
	}

	if err := os.WriteFile(packaged, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := resolveSidecarPython(); got != packaged {
		t.Fatalf("with a packaged sidecar: %q, want %q", got, packaged)
	}
	if got := os.Getenv(sidecarModelCacheEnv); got != filepath.Join(root, "models") {
		t.Fatalf("%s = %q", sidecarModelCacheEnv, got)
	}

	t.Setenv(sidecarModelCacheEnv, "/custom/cache")
	resolveSidecarPython()
	if got := os.Getenv(sidecarModelCacheEnv); got != "/custom/cache" {
		t.Fatalf("a set %s was replaced with %q", sidecarModelCacheEnv, got)
	}

	t.Setenv(sidecarPythonEnv, "/override/python")
	if got := resolveSidecarPython(); got != "/override/python" {
		t.Fatalf("the env override lost to the packaged sidecar: %q", got)
	}
}

func TestRootCommandReportsVersion(t *testing.T) {
	root := RootCommand()
	var stdout bytes.Buffer
	root.SetOut(&stdout)
	root.SetArgs([]string{"--version"})
	t.Cleanup(func() {
		root.SetOut(nil)
		root.SetArgs(nil)
	})
	if err := root.Execute(); err != nil || stdout.String() != "sesame-street-reader version dev\n" {
		t.Fatalf("stdout = %q, err = %v", stdout.String(), err)
	}
}
