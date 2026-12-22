package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/google/go-cmp/cmp"
)

var (
	buildDir  string
	buildMu   sync.Mutex
	buildDone = map[string]string{}
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "mcpb-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	buildDir = dir
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// crossBuild builds the Go package pkg (relative to the repository root) for
// goos/goarch once per test run and returns the file's path. The tiny
// scripts/install-tests/fakeuv program stands in for each executable.
func crossBuild(t *testing.T, goos, goarch, pkg string) string {
	t.Helper()
	key := goos + "/" + goarch + "/" + pkg
	buildMu.Lock()
	defer buildMu.Unlock()
	if out, ok := buildDone[key]; ok {
		return out
	}
	name := "bin"
	if goos == "windows" {
		name += ".exe"
	}
	out := filepath.Join(buildDir, strings.ReplaceAll(key, "/", "_"), name)
	cmd := exec.Command("go", "build", "-trimpath", "-o", out, pkg) //nolint:gosec // fixed arguments
	cmd.Dir = repoRoot(t)
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=0")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build %s for %s/%s: %v\n%s", pkg, goos, goarch, err, output)
	}
	buildDone[key] = out
	return out
}

const fakeUVPackage = "./scripts/install-tests/fakeuv"

func readBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func writeBytes(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o755); err != nil {
		t.Fatal(err)
	}
}

// uvTarGz builds an archive shaped like the official macOS uv release.
func uvTarGz(t *testing.T, uv []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, f := range []struct {
		name string
		body []byte
	}{{"uv-aarch64-apple-darwin/uvx", []byte("uvx stand-in")}, {"uv-aarch64-apple-darwin/uv", uv}} {
		if err := tw.WriteHeader(&tar.Header{Name: f.name, Mode: 0o755, Size: int64(len(f.body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(f.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// uvZip builds an archive shaped like the official Windows uv release.
func uvZip(t *testing.T, uv []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range []struct {
		name string
		body []byte
	}{{"uvx.exe", []byte("uvx stand-in")}, {"uv.exe", uv}} {
		w, err := zw.Create(f.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(f.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// fixture is a repository root with pins that match its own uv archives, plus
// real executables for one platform.
type fixture struct {
	root      string
	p         platform
	exe       string
	uvArchive string
	uvBinary  []byte
}

func newFixture(t *testing.T, platformName string) fixture {
	t.Helper()
	p := platforms[platformName]
	uvBinary := readBytes(t, crossBuild(t, p.GOOS, p.GOARCH, fakeUVPackage))
	mac := uvTarGz(t, readBytes(t, crossBuild(t, "darwin", "arm64", fakeUVPackage)))
	win := uvZip(t, readBytes(t, crossBuild(t, "windows", "amd64", fakeUVPackage)))
	root := pinFixture(t, map[string]string{
		windowsPinPath: "UV_VERSION=0.13.13\nUV_ZIP_SHA256=" + sha256Hex(win) + "\n",
		macosPinPath:   "UV_VERSION=0.13.13\nUV_TGZ_SHA256=" + sha256Hex(mac) + "\n",
	})
	writeBytes(t, filepath.Join(root, "LICENSE"), []byte("repository licence"))
	writeBytes(t, filepath.Join(root, "NOTICE"), []byte("repository notice"))
	archive := mac
	if p.GOOS == "windows" {
		archive = win
	}
	archivePath := filepath.Join(t.TempDir(), p.UVArchive)
	writeBytes(t, archivePath, archive)
	return fixture{root: root, p: p, exe: crossBuild(t, p.GOOS, p.GOARCH, fakeUVPackage), uvArchive: archivePath, uvBinary: uvBinary}
}

// invoke runs the tool and returns its exit code and streams.
func invoke(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func (f fixture) assemble(out string) (int, string, string) {
	return invoke("assemble", "--platform", f.p.Name, "--version", "1.2.3", "--exe", f.exe,
		"--uv-archive", f.uvArchive, "--out", out, "--root", f.root)
}

func (f fixture) verify(bundle string) (int, string, string) {
	return invoke("verify", "--platform", f.p.Name, "--bundle", bundle, "--uv-archive", f.uvArchive, "--root", f.root)
}

func zipEntries(t *testing.T, path string) (names []string, files map[string]*zip.File) {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = zr.Close() })
	files = map[string]*zip.File{}
	for _, f := range zr.File {
		names = append(names, f.Name)
		files[f.Name] = f
	}
	return names, files
}

func readZipFile(t *testing.T, f *zip.File) []byte {
	t.Helper()
	rc, err := f.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rc.Close() }()
	data, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestAssembleBuildsAValidBundleForEachPlatform(t *testing.T) {
	tests := []struct {
		platform string
		file     string
		entries  []string
	}{
		{"darwin-arm64", "sesame-street-reader_darwin_arm64.mcpb", []string{
			"manifest.json", "server/sesame-street-reader", "server/uv/uv",
			"server/uv/LICENSE-MIT", "server/uv/LICENSE-APACHE", "LICENSE", "NOTICE"}},
		{"windows-amd64", "sesame-street-reader_windows_amd64.mcpb", []string{
			"manifest.json", "server/sesame-street-reader.exe", "server/uv/uv.exe",
			"server/uv/LICENSE-MIT", "server/uv/LICENSE-APACHE", "LICENSE", "NOTICE"}},
	}
	for _, tt := range tests {
		t.Run(tt.platform, func(t *testing.T) {
			f := newFixture(t, tt.platform)
			out := t.TempDir()
			if code, stdout, stderr := f.assemble(out); code != 0 {
				t.Fatalf("assemble exit %d: %s%s", code, stdout, stderr)
			}
			bundle := filepath.Join(out, tt.file)
			names, files := zipEntries(t, bundle)
			if diff := cmp.Diff(tt.entries, names); diff != "" {
				t.Fatalf("entries (-want +got):\n%s", diff)
			}
			if got := readZipFile(t, files[tt.entries[2]]); !bytes.Equal(got, f.uvBinary) {
				t.Error("the bundled uv is not the binary from the verified archive")
			}
			if got := readZipFile(t, files["LICENSE"]); string(got) != "repository licence" {
				t.Errorf("LICENSE = %q", got)
			}
			for _, name := range tt.entries[1:3] {
				if files[name].Mode()&0o111 == 0 {
					t.Errorf("%s is not executable: %v", name, files[name].Mode())
				}
			}
			sum := string(readBytes(t, bundle+".sha256"))
			if want := sha256Hex(readBytes(t, bundle)) + "  " + tt.file + "\n"; sum != want {
				t.Errorf(".sha256 = %q, want %q", sum, want)
			}
			if code, stdout, stderr := f.verify(bundle); code != 0 || !strings.Contains(stdout, "7 entries") {
				t.Fatalf("verify exit %d: %s%s", code, stdout, stderr)
			}

			// Identical inputs give a byte-identical bundle.
			again := t.TempDir()
			if code, _, stderr := f.assemble(again); code != 0 {
				t.Fatal(stderr)
			}
			if !bytes.Equal(readBytes(t, bundle), readBytes(t, filepath.Join(again, tt.file))) {
				t.Error("assembling twice gave different bundles")
			}
		})
	}
}

func TestBundleManifestHasTheApprovedLaunchSettings(t *testing.T) {
	f := newFixture(t, "darwin-arm64")
	out := t.TempDir()
	if code, _, stderr := f.assemble(out); code != 0 {
		t.Fatal(stderr)
	}
	_, files := zipEntries(t, filepath.Join(out, f.p.BundleFile))
	var got map[string]any
	if err := json.Unmarshal(readZipFile(t, files["manifest.json"]), &got); err != nil {
		t.Fatal(err)
	}
	server := got["server"].(map[string]any)
	config := server["mcp_config"].(map[string]any)
	if server["type"] != "binary" || config["command"] != "${__dirname}/server/sesame-street-reader" {
		t.Errorf("server = %v", server)
	}
	wantArgs := []any{"mcp", "--read-only", "${user_config.read_only}", "--writable", "${user_config.writable}"}
	if diff := cmp.Diff(wantArgs, config["args"]); diff != "" {
		t.Errorf("args (-want +got):\n%s", diff)
	}
	wantEnv := map[string]any{
		"SESAME_MCP_AUTO_INSTALL":      "${user_config.auto_install}",
		"SESAME_MCP_WRITABLE_ANYWHERE": "${user_config.writable_anywhere}",
	}
	if diff := cmp.Diff(wantEnv, config["env"]); diff != "" {
		t.Errorf("env (-want +got):\n%s", diff)
	}
	if got["version"] != "1.2.3" {
		t.Errorf("version = %v", got["version"])
	}
}

// The wrong architecture never ships: assemble refuses it, and verify rejects a
// bundle that carries it.
func TestWrongArchitectureIsRejected(t *testing.T) {
	tests := []struct {
		name, platform, goos, goarch, want string
	}{
		{"macOS bundle with an Intel executable", "darwin-arm64", "darwin", "amd64", "cpu"},
		{"macOS bundle with a Linux executable", "darwin-arm64", "linux", "arm64", "ELF"},
		{"macOS bundle with a Windows executable", "darwin-arm64", "windows", "amd64", "PE"},
		{"Windows bundle with an arm64 executable", "windows-amd64", "windows", "arm64", "machine"},
		{"Windows bundle with a macOS executable", "windows-amd64", "darwin", "arm64", "Mach-O"},
		{"Windows bundle with a Linux executable", "windows-amd64", "linux", "amd64", "ELF"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, tt.platform)
			f.exe = crossBuild(t, tt.goos, tt.goarch, fakeUVPackage)
			out := t.TempDir()
			code, _, stderr := f.assemble(out)
			if code != 1 || !strings.Contains(stderr, tt.want) {
				t.Fatalf("assemble exit %d, stderr %q, want exit 1 naming %q", code, stderr, tt.want)
			}
			if entries, _ := os.ReadDir(out); len(entries) != 0 {
				t.Errorf("a refused assemble wrote %d files", len(entries))
			}
		})
	}

	// A bundle built by other means is checked on its own.
	f := newFixture(t, "windows-amd64")
	bundle := f.bundleWith(t, func(in *bundleInputs) { in.exe = readBytes(t, crossBuild(t, "windows", "arm64", fakeUVPackage)) })
	if code, _, stderr := f.verify(bundle); code != 1 || !strings.Contains(stderr, "server/sesame-street-reader.exe") || !strings.Contains(stderr, "machine") {
		t.Fatalf("verify exit %d, stderr %q", code, stderr)
	}
}

// bundleWith writes a bundle assembled from the fixture's real inputs after a
// mutation, with a matching .sha256, and returns its path.
func (f fixture) bundleWith(t *testing.T, mutate func(*bundleInputs)) string {
	t.Helper()
	pin, err := loadPins(f.root)
	if err != nil {
		t.Fatal(err)
	}
	in, err := loadInputs(f.p, pin, f.root, f.exe, f.uvArchive)
	if err != nil {
		t.Fatal(err)
	}
	if in.manifest, err = buildManifest(f.p, "1.2.3").marshal(); err != nil {
		t.Fatal(err)
	}
	mutate(&in.bundleInputs)
	data, err := buildBundle(f.p, in.bundleInputs)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), f.p.BundleFile)
	writeBytes(t, path, data)
	writeBytes(t, path+".sha256", []byte(sha256Hex(data)+"  "+f.p.BundleFile+"\n"))
	return path
}

func TestUVArchiveMustMatchItsPin(t *testing.T) {
	f := newFixture(t, "darwin-arm64")
	// Any other bytes under the pinned name.
	writeBytes(t, f.uvArchive, uvTarGz(t, []byte("a different uv")))
	out := t.TempDir()
	code, _, stderr := f.assemble(out)
	if code != 1 || !strings.Contains(stderr, "sha256") || !strings.Contains(stderr, "pin") {
		t.Fatalf("assemble exit %d, stderr %q, want a pin mismatch", code, stderr)
	}
	if entries, _ := os.ReadDir(out); len(entries) != 0 {
		t.Errorf("a refused assemble wrote %d files", len(entries))
	}
}

func TestVerifyRejectsABundleWithAnUnpinnedUV(t *testing.T) {
	f := newFixture(t, "darwin-arm64")
	bundle := f.bundleWith(t, func(in *bundleInputs) {
		// Right architecture and name, wrong bytes.
		in.uv = append(append([]byte{}, in.uv...), 0)
	})
	if code, _, stderr := f.verify(bundle); code != 1 || !strings.Contains(stderr, "is not the uv 0.13.13") {
		t.Fatalf("verify exit %d, stderr %q", code, stderr)
	}
}

func TestVerifyRejectsACorruptArchive(t *testing.T) {
	f := newFixture(t, "windows-amd64")
	out := t.TempDir()
	if code, _, stderr := f.assemble(out); code != 0 {
		t.Fatal(stderr)
	}
	good := readBytes(t, filepath.Join(out, f.p.BundleFile))

	flip := func(data []byte) []byte {
		bad := append([]byte{}, data...)
		bad[len(bad)/3] ^= 0xFF // inside an entry's data
		return bad
	}
	tests := []struct {
		name string
		data []byte
	}{
		{"not a zip", []byte("this is not an archive")},
		{"truncated", good[:len(good)/2]},
		{"empty", nil},
		{"a flipped byte in the data", flip(good)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), f.p.BundleFile)
			writeBytes(t, path, tt.data)
			// The companion matches the corrupt file, so only the archive check can fail.
			writeBytes(t, path+".sha256", []byte(sha256Hex(tt.data)+"  "+f.p.BundleFile+"\n"))
			if code, stdout, stderr := f.verify(path); code != 1 {
				t.Fatalf("verify exit %d, want 1 (stdout %q, stderr %q)", code, stdout, stderr)
			}
		})
	}
}

func TestVerifyRejectsBrokenBundles(t *testing.T) {
	f := newFixture(t, "darwin-arm64")
	tests := []struct {
		name   string
		mutate func(*bundleInputs)
		want   string
	}{
		{"manifest launches the wrong command", func(in *bundleInputs) {
			in.manifest = bytes.ReplaceAll(in.manifest, []byte("${__dirname}/server/sesame-street-reader"), []byte("sesame-street-reader"))
		}, "server.mcp_config.command"},
		{"manifest drops a folder marker", func(in *bundleInputs) {
			in.manifest = bytes.ReplaceAll(in.manifest, []byte(`"--writable",`), nil)
		}, "server.mcp_config.args"},
		{"manifest drops the auto_install setting", func(in *bundleInputs) {
			in.manifest = bytes.ReplaceAll(in.manifest, []byte(`"auto_install": {`), []byte(`"extra": {`))
		}, "user_config"},
		{"manifest drops the writable_anywhere setting", func(in *bundleInputs) {
			in.manifest = bytes.ReplaceAll(in.manifest, []byte(`"writable_anywhere": {`), []byte(`"extra": {`))
		}, "user_config"},
		{"manifest has an unknown key", func(in *bundleInputs) {
			in.manifest = bytes.Replace(in.manifest, []byte(`"license": "MIT",`), []byte(`"license": "MIT", "surprise": 1,`), 1)
		}, "surprise"},
		{"uv licence differs", func(in *bundleInputs) { in.licences["LICENSE-MIT"] = []byte("edited") }, "LICENSE-MIT"},
		{"NOTICE differs", func(in *bundleInputs) { in.notice = []byte("edited") }, "NOTICE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bundle := f.bundleWith(t, tt.mutate)
			code, _, stderr := f.verify(bundle)
			if code != 1 || !strings.Contains(stderr, tt.want) {
				t.Fatalf("verify exit %d, stderr %q, want exit 1 naming %q", code, stderr, tt.want)
			}
		})
	}
}

func TestVerifyChecksTheEntriesAndTheChecksum(t *testing.T) {
	f := newFixture(t, "windows-amd64")
	out := t.TempDir()
	if code, _, stderr := f.assemble(out); code != 0 {
		t.Fatal(stderr)
	}
	good := filepath.Join(out, f.p.BundleFile)

	t.Run("tampered checksum", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), f.p.BundleFile)
		writeBytes(t, path, readBytes(t, good))
		writeBytes(t, path+".sha256", []byte(strings.Repeat("0", 64)+"  "+f.p.BundleFile+"\n"))
		if code, _, stderr := f.verify(path); code != 1 || !strings.Contains(stderr, "sha256 mismatch") {
			t.Fatalf("exit %d, stderr %q", code, stderr)
		}
	})
	t.Run("missing checksum", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), f.p.BundleFile)
		writeBytes(t, path, readBytes(t, good))
		if code, _, stderr := f.verify(path); code != 1 || !strings.Contains(stderr, "sha256 file") {
			t.Fatalf("exit %d, stderr %q", code, stderr)
		}
	})
	t.Run("extra and missing entries", func(t *testing.T) {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for _, name := range []string{"manifest.json", "server/sesame-street-reader.exe", "stray.txt"} {
			w, _ := zw.Create(name)
			_, _ = w.Write([]byte("x"))
		}
		_ = zw.Close()
		path := filepath.Join(t.TempDir(), f.p.BundleFile)
		writeBytes(t, path, buf.Bytes())
		writeBytes(t, path+".sha256", []byte(sha256Hex(buf.Bytes())+"  "+f.p.BundleFile+"\n"))
		code, _, stderr := f.verify(path)
		for _, want := range []string{"unexpected entry stray.txt", "missing entry server/uv/uv.exe"} {
			if code != 1 || !strings.Contains(stderr, want) {
				t.Errorf("exit %d, stderr %q, want %q", code, stderr, want)
			}
		}
	})
}

func TestUsageErrorsExitTwo(t *testing.T) {
	for _, args := range [][]string{
		nil,
		{"nope"},
		{"assemble"},
		{"assemble", "--platform", "linux-amd64", "--version", "1.0.0", "--exe", "x", "--uv-archive", "y", "--out", "z"},
		{"assemble", "--platform", "darwin-arm64", "--version", "v1.0.0", "--exe", "x", "--uv-archive", "y", "--out", "z"},
		{"verify", "--platform", "darwin-arm64"},
		{"check-uv-pins", "stray"},
	} {
		if code, _, stderr := invoke(args...); code != 2 {
			t.Errorf("run(%q) exit %d, want 2 (stderr %q)", args, code, stderr)
		}
	}
}

func TestCheckUVPinsCommandFailsOnDrift(t *testing.T) {
	good := pinFixture(t, nil)
	if code, stdout, stderr := invoke("check-uv-pins", "--root", good); code != 0 || !strings.Contains(stdout, "uv 0.13.13") {
		t.Fatalf("exit %d: %s%s", code, stdout, stderr)
	}
	drifted := pinFixture(t, map[string]string{macosPinPath: "UV_VERSION=0.14.0\nUV_TGZ_SHA256=" + hashB + "\n"})
	if code, _, stderr := invoke("check-uv-pins", "--root", drifted); code != 1 || !strings.Contains(stderr, "drifted") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
}
