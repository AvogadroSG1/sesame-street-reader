package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	hashA = "b656d0fee47bfac6d2656743c74131b248aaadcfa7359fa0b0c05b07d8ed576a"
	hashB = "9e859ab62a9ad9a37ad8f33bb6982fd1529f1d6cd166355b77eb30fec703a5e5"

	windowsPinPath = "packaging/windows/uv.env"
	macosPinPath   = "packaging/macos/uv.env"
)

// pinFixture writes a packaging tree and returns its root. Each file is
// replaced by an override, and an override of "-" removes it.
func pinFixture(t *testing.T, overrides map[string]string) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		windowsPinPath:                     "UV_VERSION=0.13.13\nUV_ZIP_SHA256=" + hashA + "\n",
		macosPinPath:                       "UV_VERSION=0.13.13\nUV_TGZ_SHA256=" + hashB + "\n",
		"packaging/windows/LICENSE-MIT":    "mit",
		"packaging/windows/LICENSE-APACHE": "apache",
	}
	for name, body := range overrides {
		files[name] = body
	}
	for name, body := range files {
		if body == "-" {
			continue
		}
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestLoadPinsAcceptsPinsThatAreInStep(t *testing.T) {
	got, err := loadPins(pinFixture(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != "0.13.13" || got.WindowsSHA256 != hashA || got.DarwinSHA256 != hashB {
		t.Fatalf("pins = %+v", got)
	}
	if len(got.Licences) != 2 {
		t.Fatalf("licences = %v, want LICENSE-MIT and LICENSE-APACHE", got.Licences)
	}
}

// A uv bump must change the Windows and macOS pins together.
func TestLoadPinsFailsWhenThePinsDrift(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]string
		want      string
	}{
		{"macOS lags behind", map[string]string{
			windowsPinPath: "UV_VERSION=0.14.0\nUV_ZIP_SHA256=" + hashA + "\n",
		}, "0.14.0"},
		{"Windows lags behind", map[string]string{
			macosPinPath: "UV_VERSION=0.14.0\nUV_TGZ_SHA256=" + hashB + "\n",
		}, "0.13.13"},
		{"macOS pin is missing", map[string]string{macosPinPath: "-"}, "uv.env"},
		{"macOS hash is not hex", map[string]string{
			macosPinPath: "UV_VERSION=0.13.13\nUV_TGZ_SHA256=ZZ\n",
		}, "UV_TGZ_SHA256"},
		{"macOS hash is uppercase", map[string]string{
			macosPinPath: "UV_VERSION=0.13.13\nUV_TGZ_SHA256=" + strings.ToUpper(hashB) + "\n",
		}, "UV_TGZ_SHA256"},
		{"macOS hash is missing", map[string]string{macosPinPath: "UV_VERSION=0.13.13\n"}, "missing UV_TGZ_SHA256"},
		{"macOS pin takes a Windows key", map[string]string{
			macosPinPath: "UV_VERSION=0.13.13\nUV_TGZ_SHA256=" + hashB + "\nUV_ZIP_SHA256=" + hashA + "\n",
		}, "unknown key UV_ZIP_SHA256"},
		{"version below the minimum", map[string]string{
			windowsPinPath: "UV_VERSION=0.6.7\nUV_ZIP_SHA256=" + hashA + "\n",
			macosPinPath:   "UV_VERSION=0.6.7\nUV_TGZ_SHA256=" + hashB + "\n",
		}, "older than the minimum"},
		{"licence is missing", map[string]string{"packaging/windows/LICENSE-APACHE": "-"}, "LICENSE-APACHE"},
		{"licence is empty", map[string]string{"packaging/windows/LICENSE-MIT": ""}, "empty"},
		{"duplicate key", map[string]string{
			macosPinPath: "UV_VERSION=0.13.13\nUV_VERSION=0.13.13\nUV_TGZ_SHA256=" + hashB + "\n",
		}, "duplicate key"},
		{"byte-order mark", map[string]string{
			macosPinPath: "\xEF\xBB\xBFUV_VERSION=0.13.13\nUV_TGZ_SHA256=" + hashB + "\n",
		}, "byte-order mark"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadPins(pinFixture(t, tt.overrides))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want one containing %q", err, tt.want)
			}
		})
	}
}

// The real pin files in this repository must be in step. This is the check
// that stops a one-sided uv bump from merging.
func TestRepositoryPinsAreInStep(t *testing.T) {
	pins, err := loadPins(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := checkSHA256(pins.WindowsSHA256); err != nil {
		t.Fatal(err)
	}
	if err := checkSHA256(pins.DarwinSHA256); err != nil {
		t.Fatal(err)
	}
}

// repoRoot finds the module root from the package directory.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
		t.Fatalf("repository root %s: %v", dir, err)
	}
	return dir
}
