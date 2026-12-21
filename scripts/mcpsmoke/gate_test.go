package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// hostPlatform is the bundle layout for the OS running the test. Linux borrows
// the macOS layout: both look for server/uv/uv.
func hostPlatform() string {
	if runtime.GOOS == "windows" {
		return "windows-amd64"
	}
	return "darwin-arm64"
}

type bundleFixture struct {
	path    string
	version string
}

// makeBundle writes a bundle whose executable is the stand-in server, with its
// .sha256 companion, the way scripts/mcpb assemble does.
func makeBundle(t *testing.T, mutate func(entries map[string][]byte)) bundleFixture {
	t.Helper()
	p := platforms[hostPlatform()]
	exe, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	manifest := `{"manifest_version":"0.4","name":"sesame-street-reader","version":"1.2.3","server":{"type":"binary","entry_point":"server/` + p.Exe +
		`","mcp_config":{"command":"${__dirname}/server/` + p.Exe +
		`","args":["mcp","--read-only","${user_config.read_only}","--writable","${user_config.writable}"],"env":{"SESAME_MCP_AUTO_INSTALL":"${user_config.auto_install}","SESAME_MCP_WRITABLE_ANYWHERE":"${user_config.writable_anywhere}"}}}}`
	entries := map[string][]byte{
		"manifest.json":         []byte(manifest),
		"server/" + p.Exe:       exe,
		"server/uv/" + p.UV:     []byte("uv"),
		"server/uv/LICENSE-MIT": []byte("mit"),
	}
	if mutate != nil {
		mutate(entries)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range entries {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		header.SetMode(0o755)
		w, err := zw.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), p.BundleFile)
	writeBundleFiles(t, path, buf.Bytes())
	return bundleFixture{path: path, version: "1.2.3"}
}

func writeBundleFiles(t *testing.T, path string, data []byte) {
	t.Helper()
	sum := sha256.Sum256(data)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	line := hex.EncodeToString(sum[:]) + "  " + filepath.Base(path) + "\n"
	if err := os.WriteFile(path+".sha256", []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
}

func gateOptions(t *testing.T, b bundleFixture, faults string) GateOptions {
	t.Helper()
	return GateOptions{
		Platform: hostPlatform(), Bundle: b.path, Version: b.version, Workdir: t.TempDir(),
		SetupTimeout: time.Minute, ExtraEnv: []string{"MCPSMOKE_FAKE=" + faults},
	}
}

func fastPolling(t *testing.T) {
	t.Helper()
	old := pollInterval
	pollInterval = 10 * time.Millisecond
	t.Cleanup(func() { pollInterval = old })
}

func TestGateRunsSetupThenRepairFromTheUnpackedBundle(t *testing.T) {
	fastPolling(t)
	b := makeBundle(t, nil)
	opts := gateOptions(t, b, "ok")
	got, err := Gate(context.Background(), opts)
	if err != nil {
		t.Fatalf("gate failed: %v", err)
	}
	if got.Setup != "pass" || got.Repair != "pass" || got.Metrics != 13 {
		t.Errorf("result = %+v, want setup and repair pass with 13 metrics", got)
	}
	data, _ := os.ReadFile(b.path)
	sum := sha256.Sum256(data)
	if got.SHA256 != hex.EncodeToString(sum[:]) {
		t.Errorf("result hash %s is not the hash of the bundle bytes it tested", got.SHA256)
	}
	// The result is written beside the bundle, for verify-tested.
	var onDisk GateResult
	raw, err := os.ReadFile(b.path + ".gate.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &onDisk); err != nil || onDisk != got {
		t.Errorf("gate.json = %+v (%v), want %+v", onDisk, err, got)
	}
}

func TestGateFailuresBlockAndNameThePhase(t *testing.T) {
	fastPolling(t)
	cases := []struct {
		name   string
		faults string
		mutate func(map[string][]byte)
		want   []string
	}{
		{"models never become available", "gap", nil, []string{"setup", "gliner"}},
		{"the executable is the wrong release", "badversion", nil, []string{"setup", "--version printed"}},
		{"deleting the environment changes nothing", "stubborn", nil, []string{"repair", "damage"}},
		{"no repair command is offered", "nohint", nil, []string{"repair", "repair_command"}},
		{"the repair command installs nothing", "repairfails", nil, []string{"repair", "after the manual repair"}},
		{"the bundle has no uv", "ok", func(e map[string][]byte) { delete(e, "server/uv/"+platforms[hostPlatform()].UV) }, []string{"bundle", "uv"}},
		{"the manifest names another command", "ok", func(e map[string][]byte) {
			e["manifest.json"] = []byte(`{"server":{"mcp_config":{"command":"x","args":["mcp"]}}}`)
		}, []string{"manifest"}},
		{"an entry escapes the bundle", "ok", func(e map[string][]byte) { e["../evil"] = []byte("x") }, []string{"unpack", "escapes"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := makeBundle(t, tc.mutate)
			_, err := Gate(context.Background(), gateOptions(t, b, tc.faults))
			if err == nil {
				t.Fatal("gate passed, want a failure that blocks publication")
			}
			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q lacks %q", err, want)
				}
			}
			if _, statErr := os.Stat(b.path + ".gate.json"); statErr == nil {
				t.Error("a failed gate left a gate.json that would vouch for the bundle")
			}
		})
	}
}

func TestGateRejectsABundleThatDiffersFromItsChecksum(t *testing.T) {
	b := makeBundle(t, nil)
	data, _ := os.ReadFile(b.path)
	data[len(data)/2] ^= 0xff
	if err := os.WriteFile(b.path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Gate(context.Background(), gateOptions(t, b, "ok"))
	if err == nil || !strings.Contains(err.Error(), "sha256 mismatch") {
		t.Fatalf("err = %v, want a sha256 mismatch", err)
	}
}

func TestIsolatedEnvironmentHasNoUVOnPathAndAnIsolatedSidecarRoot(t *testing.T) {
	withUV, without := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(withUV, uvFileName(runtime.GOOS)), []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	list := strings.Join([]string{withUV, without}, string(os.PathListSeparator))
	base := []string{"PATH=" + list, "Path=" + list, "HOME=/real/home", "XDG_DATA_HOME=/real/data", "SESAME_SIDECAR_PYTHON=/x", "KEEP=yes"}
	env, root := isolatedEnv(base, runtime.GOOS, home)

	get := func(key string) string {
		for _, kv := range env {
			if v, ok := strings.CutPrefix(kv, key+"="); ok {
				return v
			}
		}
		return ""
	}
	path := get("PATH")
	if strings.Contains(path, withUV) || !strings.Contains(path, without) {
		t.Errorf("PATH = %q, want the directory without uv kept and the one with uv dropped", path)
	}
	if found := findOnPath(path, uvFileName(runtime.GOOS)); found != "" {
		t.Errorf("uv is still on PATH at %s", found)
	}
	for _, key := range []string{"HOME", "USERPROFILE"} {
		if got := get(key); got != home {
			t.Errorf("%s = %q, want %q", key, got, home)
		}
	}
	if get("SESAME_SIDECAR_PYTHON") != "" || get("KEEP") != "yes" {
		t.Errorf("inherited SESAME_* must go and other variables stay: %v", env)
	}
	if get("SESAME_SIDECAR_NO_DAEMON") != "1" {
		t.Error("the gate must run the Sidecar over stdio, with no stale daemon")
	}
	if !strings.HasPrefix(root, home) || filepath.Base(root) != "sesame-street-reader" {
		t.Errorf("sidecar root %q is not an isolated sesame-street-reader directory under %q", root, home)
	}
}

// The server picks its Sidecar root from the environment the gate sets, and an
// absolute XDG_DATA_HOME wins over LOCALAPPDATA even on Windows. The gate must
// damage and repair that root, not another one.
func TestIsolatedEnvironmentRootIsTheOneTheServerUsesOnEveryOS(t *testing.T) {
	for _, goos := range []string{"linux", "darwin", "windows"} {
		t.Run(goos, func(t *testing.T) {
			home := t.TempDir()
			env, root := isolatedEnv(nil, goos, home)
			want := filepath.Join(envValue(env, "XDG_DATA_HOME"), "sesame-street-reader")
			if !filepath.IsAbs(envValue(env, "XDG_DATA_HOME")) {
				t.Fatalf("XDG_DATA_HOME = %q is not absolute; the test premise is broken", envValue(env, "XDG_DATA_HOME"))
			}
			if root != want {
				t.Errorf("root = %q, want %q (an absolute XDG_DATA_HOME takes priority)", root, want)
			}
		})
	}
}

func TestUnpackKeepsFileModes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no execute bit")
	}
	b := makeBundle(t, nil)
	dir := t.TempDir()
	data, _ := os.ReadFile(b.path)
	if err := unpackBundle(data, dir); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, "server", platforms[hostPlatform()].Exe))
	if err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Fatalf("executable mode = %v (%v), want the execute bit", info, err)
	}
}
