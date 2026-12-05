package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

const (
	repoTemplate = "../../" + defaultScoopTemplate
	repoUVEnv    = "../../" + defaultUVEnv
	testHash     = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

func runTool(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

// --- uv pin -----------------------------------------------------------------

func TestCheckUVPinRepository(t *testing.T) {
	code, out, errOut := runTool(t, "check-uv-pin", "--env", repoUVEnv)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
	pin, err := loadUVPin(repoUVEnv)
	if err != nil {
		t.Fatal(err)
	}
	want := "uv " + pin.Version + " uv-x86_64-pc-windows-msvc.zip sha256 " + pin.ZipSHA + "\n"
	if out != want {
		t.Fatalf("stdout %q, want %q", out, want)
	}
	if len(pin.Licences) != 2 {
		t.Fatalf("licences %v", pin.Licences)
	}
}

func writePinDir(t *testing.T, env string, licences map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "uv.env"), []byte(env), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, body := range licences {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, "uv.env")
}

var goodLicences = map[string]string{"LICENSE-MIT": "mit", "LICENSE-APACHE": "apache"}

func TestLoadUVPin(t *testing.T) {
	good := "# comment\n\nUV_VERSION=0.6.8\r\nUV_ZIP_SHA256=" + testHash + "\n"
	cases := []struct {
		name     string
		env      string
		licences map[string]string
		wantErr  string
	}{
		{"minimum version", good, goodLicences, ""},
		{"newer major", "UV_VERSION=1.0.0\nUV_ZIP_SHA256=" + testHash, goodLicences, ""},
		{"newer minor low patch", "UV_VERSION=0.7.0\nUV_ZIP_SHA256=" + testHash, goodLicences, ""},
		{"too old patch", "UV_VERSION=0.6.7\nUV_ZIP_SHA256=" + testHash, goodLicences, "older than the minimum 0.6.8"},
		{"too old minor", "UV_VERSION=0.5.99\nUV_ZIP_SHA256=" + testHash, goodLicences, "older than the minimum"},
		{"v prefix", "UV_VERSION=v0.13.13\nUV_ZIP_SHA256=" + testHash, goodLicences, "not a X.Y.Z version"},
		{"prerelease", "UV_VERSION=0.13.13-rc1\nUV_ZIP_SHA256=" + testHash, goodLicences, "not a X.Y.Z version"},
		{"uppercase hash", "UV_VERSION=0.13.13\nUV_ZIP_SHA256=" + strings.ToUpper(testHash), goodLicences, "64 lowercase hex"},
		{"short hash", "UV_VERSION=0.13.13\nUV_ZIP_SHA256=" + testHash[:63], goodLicences, "64 lowercase hex"},
		{"missing hash", "UV_VERSION=0.13.13\n", goodLicences, "missing UV_ZIP_SHA256"},
		{"missing version", "UV_ZIP_SHA256=" + testHash, goodLicences, "missing UV_VERSION"},
		{"duplicate key", good + "UV_VERSION=0.7.0\n", goodLicences, "duplicate key UV_VERSION"},
		{"unknown key", good + "UV_URL=x\n", goodLicences, "unknown key UV_URL"},
		{"quoted value", "UV_VERSION=\"0.13.13\"\nUV_ZIP_SHA256=" + testHash, goodLicences, "must be a literal"},
		{"spaces around equals", "UV_VERSION = 0.13.13\nUV_ZIP_SHA256=" + testHash, goodLicences, "invalid key"},
		{"export prefix", "export UV_VERSION=0.13.13\nUV_ZIP_SHA256=" + testHash, goodLicences, "invalid key"},
		{"no equals", "UV_VERSION\n", goodLicences, "want KEY=VALUE"},
		{"utf-8 bom", "\xEF\xBB\xBF" + good, goodLicences, "starts with a UTF-8 byte-order mark; save it as UTF-8 without BOM"},
		{"missing licence", good, map[string]string{"LICENSE-MIT": "mit"}, "LICENSE-APACHE"},
		{"empty licence", good, map[string]string{"LICENSE-MIT": "", "LICENSE-APACHE": "apache"}, "LICENSE-MIT is empty"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writePinDir(t, tc.env, tc.licences)
			_, err := loadUVPin(path)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

func TestCheckUVPinFailureExitCode(t *testing.T) {
	path := writePinDir(t, "UV_VERSION=0.6.7\nUV_ZIP_SHA256="+testHash, goodLicences)
	code, out, errOut := runTool(t, "check-uv-pin", "--env", path)
	if code != 1 || out != "" || !strings.Contains(errOut, "UV_VERSION") {
		t.Fatalf("exit %d stdout %q stderr %q", code, out, errOut)
	}
}

// --- version and hash -------------------------------------------------------

func TestNormalizeVersion(t *testing.T) {
	good := map[string]string{"v1.2.3": "1.2.3", "1.2.3": "1.2.3", "v0.0.0": "0.0.0", "v10.20.30": "10.20.30"}
	for in, want := range good {
		got, err := normalizeVersion(in)
		if err != nil || got != want {
			t.Errorf("normalizeVersion(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"latest", "", "v", "vv1.2.3", "V1.2.3", "1.2", "1.2.3.4", "v1.2.3-rc1", "v1.2.3+build", "01.2.3", " v1.2.3", "refs/tags/v1.2.3"} {
		if got, err := normalizeVersion(in); err == nil {
			t.Errorf("normalizeVersion(%q) = %q, want error", in, got)
		}
	}
}

func TestCheckSHA256(t *testing.T) {
	if err := checkSHA256(testHash); err != nil {
		t.Fatal(err)
	}
	for _, h := range []string{"", "not-a-hash", testHash[:63], testHash + "0", strings.ToUpper(testHash), strings.Replace(testHash, "0", "g", 1), " " + testHash[1:]} {
		if err := checkSHA256(h); !errors.Is(err, errBadSHA256) {
			t.Errorf("checkSHA256(%q) = %v, want errBadSHA256", h, err)
		}
	}
}

func TestParseSHA256Sum(t *testing.T) {
	for _, body := range []string{
		testHash + "  " + releaseZipName + "\n",
		testHash + " *" + releaseZipName + "\r\n",
		"\n" + testHash + "  " + releaseZipName,
	} {
		got, err := parseSHA256Sum([]byte(body), releaseZipName)
		if err != nil || got != testHash {
			t.Errorf("parseSHA256Sum(%q) = %q, %v", body, got, err)
		}
	}
	for _, body := range []string{
		"",
		testHash,
		testHash + "  other.zip\n",
		"nothex  " + releaseZipName,
		testHash + "  " + releaseZipName + "\n" + testHash + "  " + releaseZipName + "\n",
	} {
		if got, err := parseSHA256Sum([]byte(body), releaseZipName); err == nil {
			t.Errorf("parseSHA256Sum(%q) = %q, want error", body, got)
		}
	}
}

func TestResolveSHA256(t *testing.T) {
	file := filepath.Join(t.TempDir(), releaseZipName+".sha256")
	if err := os.WriteFile(file, []byte(testHash+"  "+releaseZipName+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	other := strings.Repeat("a", 64)
	if got, err := resolveSHA256("", file); err != nil || got != testHash {
		t.Errorf("file only: %q, %v", got, err)
	}
	if got, err := resolveSHA256(testHash, file); err != nil || got != testHash {
		t.Errorf("matching: %q, %v", got, err)
	}
	if _, err := resolveSHA256(other, file); err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Errorf("mismatch: %v", err)
	}
	if _, err := resolveSHA256("", filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("missing file: want error")
	}
}

// --- rendering --------------------------------------------------------------

func readTemplate(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(repoTemplate)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestTemplateIsValidJSONWithPlaceholders(t *testing.T) {
	tmpl := readTemplate(t)
	if !json.Valid(tmpl) {
		t.Fatal("template is not valid JSON")
	}
	for _, p := range []string{versionPlaceholder, sha256Placeholder} {
		if !bytes.Contains(tmpl, []byte(p)) {
			t.Errorf("template lacks %s", p)
		}
	}
}

func renderedManifest(t *testing.T) map[string]any {
	t.Helper()
	out, err := renderScoop(readTemplate(t), "1.2.3", testHash)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func stringLines(t *testing.T, v any, field string) string {
	t.Helper()
	arr, ok := v.([]any)
	if !ok {
		t.Fatalf("%s is %T, want a string array", field, v)
	}
	lines := make([]string, len(arr))
	for i, line := range arr {
		s, ok := line.(string)
		if !ok {
			t.Fatalf("%s[%d] is %T, want string", field, i, line)
		}
		lines[i] = s
	}
	return strings.Join(lines, "\n")
}

func TestRenderedManifestShape(t *testing.T) {
	m := renderedManifest(t)
	if m["version"] != "1.2.3" {
		t.Errorf("version %v", m["version"])
	}
	for _, key := range []string{"description", "homepage", "license"} {
		if s, _ := m[key].(string); s == "" {
			t.Errorf("%s missing", key)
		}
	}
	if m["license"] != "MIT" {
		t.Errorf("license %v, want MIT (repository LICENSE)", m["license"])
	}
	arch, _ := m["architecture"].(map[string]any)
	if len(arch) != 1 {
		t.Fatalf("architecture %v, want 64bit only", m["architecture"])
	}
	x64, _ := arch["64bit"].(map[string]any)
	wantURL := "https://github.com/AvogadroSG1/sesame-street-reader/releases/download/v1.2.3/sesame-street-reader_windows_amd64.zip"
	if x64["url"] != wantURL || x64["hash"] != testHash || len(x64) != 2 {
		t.Errorf("architecture.64bit %v", x64)
	}
	if m["bin"] != "sesame-street-reader.exe" {
		t.Errorf("bin %v, want the single string sesame-street-reader.exe", m["bin"])
	}
	for _, key := range []string{"persist", "url", "hash", "checkver", "autoupdate", "shortcuts", "env_add_path"} {
		if _, ok := m[key]; ok {
			t.Errorf("unexpected top-level %s", key)
		}
	}
}

func TestRenderedPostInstall(t *testing.T) {
	script := stringLines(t, renderedManifest(t)["post_install"], "post_install")
	for _, want := range []string{
		"if ($global) {",
		"Each user must run this once: sesame-street-reader sidecar install",
		`& "$dir\sesame-street-reader.exe" sidecar install`,
		"$LASTEXITCODE",
		"Write-Warning",
		"retry with: sesame-street-reader sidecar install",
		"https://github.com/AvogadroSG1/sesame-street-reader/blob/main/SETUP.md#smart-app-control",
		"try {",
		"catch {",
		"if ($null -ne $LASTEXITCODE -and $LASTEXITCODE -ne 0) { $sidecarExit = $LASTEXITCODE }",
		"(exit code $sidecarExit)",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("post_install lacks %q:\n%s", want, script)
		}
	}
	for _, banned := range []string{"throw", "Write-Error", "-ErrorAction Stop"} {
		if strings.Contains(script, banned) {
			t.Errorf("post_install must only warn, found %q:\n%s", banned, script)
		}
	}
	for _, line := range strings.Split(script, "\n") {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "exit") {
			t.Errorf("post_install must not exit Scoop's session: %q", line)
		}
	}
	// The global branch must come before, and exclude, the sidecar install call.
	globalBranch, rest, ok := strings.Cut(script, "} else {")
	if !ok || strings.Contains(globalBranch, "& ") || !strings.Contains(rest, "sidecar install") {
		t.Errorf("post_install must skip sidecar install when $global:\n%s", script)
	}
}

func TestRenderedNotes(t *testing.T) {
	notes := stringLines(t, renderedManifest(t)["notes"], "notes")
	for _, want := range []string{
		`%LOCALAPPDATA%\sesame-street-reader`,
		`Remove-Item -Recurse -Force "$env:LOCALAPPDATA\sesame-street-reader"`,
	} {
		if !strings.Contains(notes, want) {
			t.Errorf("notes lack %q:\n%s", want, notes)
		}
	}
}

func TestRenderScoopRejectsBadTemplates(t *testing.T) {
	cases := map[string]string{
		"leftover placeholder": `{"version":"{{VERSION}}","x":"{{OTHER}}","architecture":{"64bit":{"url":"u","hash":"{{SHA256}}"}}}`,
		"no sha placeholder":   `{"version":"{{VERSION}}"}`,
		"no version":           `{"hash":"{{SHA256}}"}`,
		"invalid json":         `{"version":"{{VERSION}}","hash":"{{SHA256}}",}`,
		"version breaks json":  `{"version":{{VERSION}},"hash":"{{SHA256}}"}`,
		"extra architecture": `{"version":"{{VERSION}}","bin":"sesame-street-reader.exe","architecture":{` +
			`"64bit":{"url":"https://github.com/AvogadroSG1/sesame-street-reader/releases/download/v{{VERSION}}/sesame-street-reader_windows_amd64.zip","hash":"{{SHA256}}"},` +
			`"32bit":{"url":"x","hash":"{{SHA256}}"}}}`,
		"wrong url": `{"version":"{{VERSION}}","bin":"sesame-street-reader.exe","architecture":{` +
			`"64bit":{"url":"https://example.com/{{VERSION}}.zip","hash":"{{SHA256}}"}}}`,
		"persist": `{"version":"{{VERSION}}","bin":"sesame-street-reader.exe","persist":"x","architecture":{` +
			`"64bit":{"url":"https://github.com/AvogadroSG1/sesame-street-reader/releases/download/v{{VERSION}}/sesame-street-reader_windows_amd64.zip","hash":"{{SHA256}}"}}}`,
		"bin array": `{"version":"{{VERSION}}","bin":["sesame-street-reader.exe","uv\\uv.exe"],"architecture":{` +
			`"64bit":{"url":"https://github.com/AvogadroSG1/sesame-street-reader/releases/download/v{{VERSION}}/sesame-street-reader_windows_amd64.zip","hash":"{{SHA256}}"}}}`,
	}
	for name, tmpl := range cases {
		t.Run(name, func(t *testing.T) {
			if out, err := renderScoop([]byte(tmpl), "1.2.3", testHash); err == nil {
				t.Fatalf("want error, got %s", out)
			}
		})
	}
}

func TestRenderScoopCommand(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "scoop.json")
	code, stdout, errOut := runTool(t, "render-scoop", "--template", repoTemplate, "--version", "v1.2.3", "--sha256", testHash, "--out", out)
	if code != 0 {
		t.Fatalf("exit %d stderr %q", code, errOut)
	}
	if !strings.Contains(stdout, "1.2.3") {
		t.Errorf("stdout %q", stdout)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	want, err := renderScoop(readTemplate(t), "1.2.3", testHash)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("written manifest differs from renderScoop output")
	}
	assertOnlyEntries(t, dir, "scoop.json")
}

func TestRenderScoopFromSHA256File(t *testing.T) {
	dir := t.TempDir()
	sumFile := filepath.Join(dir, releaseZipName+".sha256")
	if err := os.WriteFile(sumFile, []byte(testHash+"  "+releaseZipName+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "scoop.json")
	code, _, errOut := runTool(t, "render-scoop", "--template", repoTemplate, "--version", "1.2.3", "--sha256-file", sumFile, "--out", out)
	if code != 0 {
		t.Fatalf("exit %d stderr %q", code, errOut)
	}
	data, err := os.ReadFile(out)
	if err != nil || !bytes.Contains(data, []byte(`"hash": "`+testHash+`"`)) {
		t.Fatalf("rendered %s, %v", data, err)
	}
}

// assertOnlyEntries fails when dir holds anything but names (for example a
// leftover temporary file).
func assertOnlyEntries(t *testing.T, dir string, names ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if strings.Join(got, ",") != strings.Join(names, ",") {
		t.Fatalf("%s holds %v, want %v", dir, got, names)
	}
}

func TestFailedRenderWritesNothing(t *testing.T) {
	badTemplate := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(badTemplate, []byte(`{"version":"{{VERSION}}","x":"{{LEFTOVER}}","hash":"{{SHA256}}"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := map[string][]string{
		"latest":             {"--version", "latest", "--sha256", testHash},
		"bad hash":           {"--version", "v1.2.3", "--sha256", "not-a-hash"},
		"no hash":            {"--version", "v1.2.3"},
		"no version":         {"--sha256", testHash},
		"missing template":   {"--version", "v1.2.3", "--sha256", testHash, "--template", "does-not-exist.json"},
		"leftover in render": {"--version", "v1.2.3", "--sha256", testHash, "--template", badTemplate},
		"stray argument":     {"--version", "v1.2.3", "--sha256", testHash, "extra"},
		"unknown flag":       {"--version", "v1.2.3", "--sha256", testHash, "--bogus"},
		"missing sum file":   {"--version", "v1.2.3", "--sha256-file", "does-not-exist.sha256"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			out := filepath.Join(dir, "scoop.json")
			full := append([]string{"render-scoop", "--out", out}, args...)
			if !containsFlag(args, "--template") {
				full = append(full, "--template", repoTemplate)
			}
			code, stdout, errOut := runTool(t, full...)
			if code == 0 {
				t.Fatalf("exit 0, want failure (stdout %q)", stdout)
			}
			if errOut == "" {
				t.Error("want an error message on stderr")
			}
			assertOnlyEntries(t, dir)
		})
	}
}

func TestFailedRenderKeepsExistingOutput(t *testing.T) {
	out := filepath.Join(t.TempDir(), "scoop.json")
	if err := os.WriteFile(out, []byte("previous"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := runTool(t, "render-scoop", "--template", repoTemplate, "--version", "latest", "--sha256", testHash, "--out", out); code == 0 {
		t.Fatal("want failure")
	}
	if data, _ := os.ReadFile(out); string(data) != "previous" {
		t.Fatalf("output overwritten: %q", data)
	}
}

func containsFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

// --- dispatch ---------------------------------------------------------------

func TestRunUsage(t *testing.T) {
	if code, _, errOut := runTool(t); code != 2 || !strings.Contains(errOut, "check-uv-pin") || !strings.Contains(errOut, "render-scoop") {
		t.Errorf("no args: exit %d stderr %q", code, errOut)
	}
	_, _, errOut := runTool(t)
	for _, name := range []string{"assemble-zip", "verify-zip", "verify-uv-zip", "extract-uv"} {
		if !strings.Contains(errOut, name) {
			t.Errorf("usage lacks %s: %q", name, errOut)
		}
	}
	if code, _, errOut := runTool(t, "nope"); code != 2 || !strings.Contains(errOut, `unknown subcommand "nope"`) {
		t.Errorf("unknown: exit %d stderr %q", code, errOut)
	}
	if code, _, _ := runTool(t, "render-scoop", "--bogus"); code != 2 {
		t.Errorf("bad flag: exit %d, want 2", code)
	}
	if code, _, _ := runTool(t, "render-scoop", "--version", "latest", "--sha256", testHash, "--out", filepath.Join(t.TempDir(), "x")); code != 1 {
		t.Errorf("bad version: exit %d, want 1", code)
	}
}

// --- release zip ------------------------------------------------------------

// zipInputs writes a fake exe and uv.exe and returns their paths.
func zipInputs(t *testing.T) (exe, uvExe string) {
	t.Helper()
	dir := t.TempDir()
	exe = filepath.Join(dir, "sesame-street-reader.exe")
	uvExe = filepath.Join(dir, "uv.exe")
	if err := os.WriteFile(exe, []byte("fake exe"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(uvExe, []byte("fake uv"), 0o755); err != nil {
		t.Fatal(err)
	}
	return exe, uvExe
}

func assembleZip(t *testing.T) (zipPath string) {
	t.Helper()
	exe, uvExe := zipInputs(t)
	out := t.TempDir()
	code, stdout, errOut := runTool(t, "assemble-zip", "--root", "../..", "--exe", exe, "--uv-exe", uvExe, "--out", out)
	if code != 0 {
		t.Fatalf("exit %d stderr %q", code, errOut)
	}
	if !strings.Contains(stdout, "6 entries") {
		t.Errorf("stdout %q", stdout)
	}
	assertOnlyEntries(t, out, releaseZipName, releaseZipName+".sha256")
	return filepath.Join(out, releaseZipName)
}

func TestAssembleZipContents(t *testing.T) {
	zipPath := assembleZip(t)
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = zr.Close() }()
	want := map[string]string{
		"sesame-street-reader.exe": "",
		"LICENSE":                  "../../LICENSE",
		"NOTICE":                   "../../NOTICE",
		"uv/uv.exe":                "",
		"uv/LICENSE-MIT":           "../../packaging/windows/LICENSE-MIT",
		"uv/LICENSE-APACHE":        "../../packaging/windows/LICENSE-APACHE",
	}
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
		if !f.Modified.Equal(zipModTime) {
			t.Errorf("%s modified %v, want %v", f.Name, f.Modified, zipModTime)
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		switch f.Name {
		case "sesame-street-reader.exe":
			if string(got) != "fake exe" {
				t.Errorf("exe = %q", got)
			}
		case "uv/uv.exe":
			if string(got) != "fake uv" {
				t.Errorf("uv.exe = %q", got)
			}
		default:
			src, ok := want[f.Name]
			if !ok {
				t.Fatalf("unexpected entry %s", f.Name)
			}
			wantBody, err := os.ReadFile(src)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, wantBody) {
				t.Errorf("%s differs from %s", f.Name, src)
			}
		}
	}
	wantOrder := "sesame-street-reader.exe,LICENSE,NOTICE,uv/uv.exe,uv/LICENSE-MIT,uv/LICENSE-APACHE"
	if strings.Join(names, ",") != wantOrder {
		t.Fatalf("entries %v, want %s", names, wantOrder)
	}
	data, err := os.ReadFile(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	sum, err := os.ReadFile(zipPath + ".sha256")
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(data)
	if wantSum := hex.EncodeToString(h[:]) + "  " + releaseZipName + "\n"; string(sum) != wantSum {
		t.Fatalf("sha256 file %q, want %q", sum, wantSum)
	}
}

func TestAssembleZipIsDeterministic(t *testing.T) {
	exe, uvExe := zipInputs(t)
	var zips [2][]byte
	for i := range zips {
		out := t.TempDir()
		if code, _, errOut := runTool(t, "assemble-zip", "--root", "../..", "--exe", exe, "--uv-exe", uvExe, "--out", out); code != 0 {
			t.Fatalf("exit %d stderr %q", code, errOut)
		}
		data, err := os.ReadFile(filepath.Join(out, releaseZipName))
		if err != nil {
			t.Fatal(err)
		}
		zips[i] = data
		// A later modtime on the inputs must not change the zip.
		later := time.Now().Add(time.Hour)
		if err := os.Chtimes(exe, later, later); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(zips[0], zips[1]) {
		t.Fatal("two assemblies of the same inputs differ")
	}
}

func TestAssembleZipFailures(t *testing.T) {
	exe, uvExe := zipInputs(t)
	empty := filepath.Join(t.TempDir(), "empty.exe")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		args []string
		code int
	}{
		"no exe":      {[]string{"--uv-exe", uvExe}, 2},
		"no uv":       {[]string{"--exe", exe}, 2},
		"stray arg":   {[]string{"--exe", exe, "--uv-exe", uvExe, "extra"}, 2},
		"missing exe": {[]string{"--exe", exe + ".missing", "--uv-exe", uvExe}, 1},
		"empty uv":    {[]string{"--exe", exe, "--uv-exe", empty}, 1},
		"exe is dir":  {[]string{"--exe", t.TempDir(), "--uv-exe", uvExe}, 1},
		"bad root":    {[]string{"--exe", exe, "--uv-exe", uvExe, "--root", t.TempDir()}, 1},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			out := t.TempDir()
			args := append([]string{"assemble-zip", "--out", out}, tc.args...)
			if !containsFlag(tc.args, "--root") {
				args = append(args, "--root", "../..")
			}
			code, _, errOut := runTool(t, args...)
			if code != tc.code {
				t.Fatalf("exit %d, want %d (stderr %q)", code, tc.code, errOut)
			}
			if errOut == "" {
				t.Error("want an error message on stderr")
			}
			assertOnlyEntries(t, out)
		})
	}
	if code, _, _ := runTool(t, "assemble-zip", "--exe", exe, "--uv-exe", uvExe); code != 2 {
		t.Errorf("no --out: exit %d, want 2", code)
	}
}

func TestVerifyZipAcceptsAssembledZip(t *testing.T) {
	zipPath := assembleZip(t)
	code, stdout, errOut := runTool(t, "verify-zip", "--zip", zipPath)
	if code != 0 {
		t.Fatalf("exit %d stderr %q", code, errOut)
	}
	if !strings.Contains(stdout, "6 entries") {
		t.Errorf("stdout %q", stdout)
	}
}

// writeTestZip writes a zip holding names (each entry holds its own name)
// and a correct sha256sum file beside it.
func writeTestZip(t *testing.T, names ...string) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range names {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(name, "/") {
			continue // a directory entry holds no data
		}
		if _, err := w.Write([]byte(name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(t.TempDir(), releaseZipName)
	if err := os.WriteFile(zipPath, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zipPath+".sha256", []byte(sha256Line(buf.Bytes(), releaseZipName)), 0o644); err != nil {
		t.Fatal(err)
	}
	return zipPath
}

func TestVerifyZipEntryProblems(t *testing.T) {
	six := []string{"sesame-street-reader.exe", "LICENSE", "NOTICE", "uv/uv.exe", "uv/LICENSE-MIT", "uv/LICENSE-APACHE"}
	cases := map[string]struct {
		names []string
		want  []string
	}{
		"extra uvx":      {append(append([]string(nil), six...), "uv/uvx.exe"), []string{"unexpected entry uv/uvx.exe"}},
		"missing notice": {[]string{"sesame-street-reader.exe", "LICENSE", "uv/uv.exe", "uv/LICENSE-MIT", "uv/LICENSE-APACHE"}, []string{"missing entry NOTICE"}},
		"duplicate":      {append(append([]string(nil), six...), "LICENSE"), []string{"duplicate entry LICENSE"}},
		"backslash":      {[]string{"sesame-street-reader.exe", "LICENSE", "NOTICE", `uv\uv.exe`, "uv/LICENSE-MIT", "uv/LICENSE-APACHE"}, []string{`unexpected entry uv\uv.exe`, "missing entry uv/uv.exe"}},
		"directory":      {append([]string{"uv/"}, six...), []string{"unexpected entry uv/"}},
		"flat uv":        {[]string{"sesame-street-reader.exe", "LICENSE", "NOTICE", "uv.exe", "uv/LICENSE-MIT", "uv/LICENSE-APACHE"}, []string{"unexpected entry uv.exe", "missing entry uv/uv.exe"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			zipPath := writeTestZip(t, tc.names...)
			code, stdout, errOut := runTool(t, "verify-zip", "--zip", zipPath)
			if code != 1 {
				t.Fatalf("exit %d, want 1 (stdout %q)", code, stdout)
			}
			for _, w := range tc.want {
				if !strings.Contains(errOut, w) {
					t.Errorf("stderr %q lacks %q", errOut, w)
				}
			}
		})
	}
}

func TestVerifyZipChecksumProblems(t *testing.T) {
	cases := map[string]func(t *testing.T, zipPath string){
		"tampered hash": func(t *testing.T, zipPath string) {
			writeFile(t, zipPath+".sha256", testHash+"  "+releaseZipName+"\n")
		},
		"wrong name": func(t *testing.T, zipPath string) {
			data, _ := os.ReadFile(zipPath)
			writeFile(t, zipPath+".sha256", sha256Line(data, "other.zip"))
		},
		"missing sum": func(t *testing.T, zipPath string) {
			if err := os.Remove(zipPath + ".sha256"); err != nil {
				t.Fatal(err)
			}
		},
		"tampered zip": func(t *testing.T, zipPath string) {
			f, err := os.OpenFile(zipPath, os.O_APPEND|os.O_WRONLY, 0)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = f.Write([]byte("x"))
			_ = f.Close()
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			zipPath := assembleZip(t)
			mutate(t, zipPath)
			code, _, errOut := runTool(t, "verify-zip", "--zip", zipPath)
			if code != 1 || !strings.Contains(errOut, "sha256") {
				t.Fatalf("exit %d stderr %q, want exit 1 naming sha256", code, errOut)
			}
		})
	}
}

func TestVerifyZipUsageAndBadInput(t *testing.T) {
	if code, _, _ := runTool(t, "verify-zip"); code != 2 {
		t.Errorf("no --zip: exit %d, want 2", code)
	}
	notZip := filepath.Join(t.TempDir(), releaseZipName)
	writeFile(t, notZip, "not a zip")
	writeFile(t, notZip+".sha256", sha256Line([]byte("not a zip"), releaseZipName))
	if code, _, errOut := runTool(t, "verify-zip", "--zip", notZip); code != 1 || !strings.Contains(errOut, "not a valid zip") {
		t.Errorf("not a zip: exit %d stderr %q", code, errOut)
	}
	if code, _, _ := runTool(t, "verify-zip", "--zip", notZip+".missing"); code != 1 {
		t.Errorf("missing zip: exit %d, want 1", code)
	}
}

func writeFile(t *testing.T, name, body string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// --- uv zip -----------------------------------------------------------------

func TestVerifyUVZip(t *testing.T) {
	body := "pretend uv release zip"
	env := writePinDir(t, "UV_VERSION=0.6.8\nUV_ZIP_SHA256="+sha256Hex([]byte(body))+"\n", goodLicences)
	good := filepath.Join(t.TempDir(), uvZipName)
	writeFile(t, good, body)
	code, stdout, errOut := runTool(t, "verify-uv-zip", "--env", env, "--zip", good)
	if code != 0 || !strings.Contains(stdout, "0.6.8") {
		t.Fatalf("exit %d stdout %q stderr %q", code, stdout, errOut)
	}
	bad := filepath.Join(t.TempDir(), uvZipName)
	writeFile(t, bad, body+"!")
	if code, _, errOut := runTool(t, "verify-uv-zip", "--env", env, "--zip", bad); code != 1 || !strings.Contains(errOut, "UV_ZIP_SHA256") {
		t.Errorf("mismatch: exit %d stderr %q", code, errOut)
	}
	if code, _, errOut := runTool(t, "verify-uv-zip", "--zip", bad, "--env", repoUVEnv); code != 1 || !strings.Contains(errOut, "UV_ZIP_SHA256") {
		t.Errorf("repository pin: exit %d stderr %q", code, errOut)
	}
	if code, _, _ := runTool(t, "verify-uv-zip", "--env", env); code != 2 {
		t.Errorf("no --zip: exit %d, want 2", code)
	}
	if code, _, _ := runTool(t, "verify-uv-zip", "--env", env, "--zip", bad+".missing"); code != 1 {
		t.Errorf("missing zip: exit %d, want 1", code)
	}
}

func uvZip(t *testing.T, entries map[string]string) string {
	t.Helper()
	names := make([]string, 0, len(entries))
	for name := range entries {
		names = append(names, name)
	}
	sort.Strings(names)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range names {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(name, "/") {
			continue // a directory entry holds no data
		}
		if _, err := w.Write([]byte(entries[name])); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), uvZipName)
	if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestExtractUV(t *testing.T) {
	ok := map[string]map[string]string{
		"top level": {"uv.exe": "UV", "uvx.exe": "UVX", "uvw.exe": "UVW"},
		"nested":    {"uv-x86_64-pc-windows-msvc/": "", "uv-x86_64-pc-windows-msvc/uv.exe": "UV", "uv-x86_64-pc-windows-msvc/uvx.exe": "UVX"},
	}
	for name, entries := range ok {
		t.Run(name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "uv.exe")
			code, _, errOut := runTool(t, "extract-uv", "--zip", uvZip(t, entries), "--out", out)
			if code != 0 {
				t.Fatalf("exit %d stderr %q", code, errOut)
			}
			if got, _ := os.ReadFile(out); string(got) != "UV" {
				t.Fatalf("uv.exe = %q", got)
			}
		})
	}
	bad := map[string]map[string]string{
		"none":  {"uvx.exe": "UVX"},
		"two":   {"a/uv.exe": "A", "b/uv.exe": "B"},
		"empty": {"uv.exe": ""},
	}
	for name, entries := range bad {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			code, _, errOut := runTool(t, "extract-uv", "--zip", uvZip(t, entries), "--out", filepath.Join(dir, "uv.exe"))
			if code != 1 || errOut == "" {
				t.Fatalf("exit %d stderr %q, want 1", code, errOut)
			}
			assertOnlyEntries(t, dir)
		})
	}
	if code, _, _ := runTool(t, "extract-uv", "--zip", "x.zip"); code != 2 {
		t.Errorf("no --out: exit %d, want 2", code)
	}
}
