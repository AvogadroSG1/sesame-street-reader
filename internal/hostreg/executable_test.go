package hostreg_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostreg"
)

// link makes path another name for the file target: a symlink when the system
// allows it, otherwise a hard link. Both keep file identity.
func link(t *testing.T, target, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err == nil {
		return
	}
	if err := os.Link(target, path); err != nil {
		t.Skipf("cannot link files here: %v", err)
	}
}

func hardLink(t *testing.T, target, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(target, path); err != nil {
		t.Skipf("cannot hard link here: %v", err)
	}
}

// Decision 16 "Executable and consent": the stable spelling per channel.
func TestResolveExecutableStableSpellings(t *testing.T) {
	t.Run("Homebrew keeps the linked bin path, not the Cellar path", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Homebrew is not a Windows install channel")
		}
		prefix := filepath.Join(t.TempDir(), "opt", "homebrew")
		cellar := filepath.Join(prefix, "Cellar", "sesame-street-reader", "0.3.0", "bin", "sesame-street-reader")
		writeExecutable(t, cellar)
		stable := filepath.Join(prefix, "bin", "sesame-street-reader")
		link(t, cellar, stable)
		got, err := hostreg.ResolveExecutable(cellar, "")
		if err != nil || got != stable {
			t.Fatalf("running from the Cellar: got %q, %v; want %q", got, err, stable)
		}
		got, err = hostreg.ResolveExecutable(stable, "")
		if err != nil || got != stable {
			t.Fatalf("running from the link: got %q, %v; want %q", got, err, stable)
		}
	})

	t.Run("Scoop keeps the current path under the Scoop root", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "scoop")
		versioned := filepath.Join(root, "apps", "sesame-street-reader", "0.3.0", "sesame-street-reader.exe")
		writeExecutable(t, versioned)
		current := filepath.Join(root, "apps", "sesame-street-reader", "current", "sesame-street-reader.exe")
		hardLink(t, versioned, current) // a junction on Windows; identity is what matters
		if runtime.GOOS == "windows" {
			if got, err := hostreg.ResolveExecutable(versioned, ""); err != nil || !strings.EqualFold(got, current) {
				t.Fatalf("got %q, %v; want %q", got, err, current)
			}
			return
		}
		got, err := hostreg.ResolveExecutable(versioned, "")
		if err != nil || got != current {
			t.Fatalf("got %q, %v; want %q", got, err, current)
		}
	})

	t.Run("Install Script keeps the fixed install folder, custom or default", func(t *testing.T) {
		for _, dir := range []string{
			filepath.Join("AppData", "Local", "Programs", "sesame-street-reader"),
			filepath.Join("tools", "My Tools", "ssr"), // -InstallDir
		} {
			installed := filepath.Join(t.TempDir(), dir, "sesame-street-reader.exe")
			writeExecutable(t, installed)
			writeExecutable(t, filepath.Join(filepath.Dir(installed), "uv", "uv.exe"))
			got, err := hostreg.ResolveExecutable(installed, "")
			if err != nil || got != installed {
				t.Fatalf("%s: got %q, %v; want %q", dir, got, err, installed)
			}
		}
	})

	t.Run("a source build is ambiguous and asks for --executable", func(t *testing.T) {
		built := filepath.Join(t.TempDir(), "go", "bin", "sesame-street-reader"+exeSuffix())
		writeExecutable(t, built)
		if got, err := hostreg.ResolveExecutable(built, ""); err == nil {
			t.Fatalf("resolved %q for an ambiguous install", got)
		} else if !strings.Contains(err.Error(), "no stable path") {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("a stable candidate that is another file is refused", func(t *testing.T) {
		prefix := filepath.Join(t.TempDir(), "brew")
		cellar := filepath.Join(prefix, "Cellar", "sesame-street-reader", "0.3.0", "bin", "sesame-street-reader")
		writeExecutable(t, cellar)
		writeExecutable(t, filepath.Join(prefix, "bin", "sesame-street-reader")) // a different copy
		if got, err := hostreg.ResolveExecutable(cellar, ""); err == nil {
			t.Fatalf("guessed %q between two copies", got)
		}
	})

	t.Run("--executable overrides the channel and must pass the same check", func(t *testing.T) {
		prefix := filepath.Join(t.TempDir(), "brew")
		cellar := filepath.Join(prefix, "Cellar", "sesame-street-reader", "0.3.0", "bin", "sesame-street-reader"+exeSuffix())
		writeExecutable(t, cellar)
		link(t, cellar, filepath.Join(prefix, "bin", "sesame-street-reader"+exeSuffix()))
		override := filepath.Join(t.TempDir(), "mine", "ssr"+exeSuffix())
		hardLink(t, cellar, override)
		got, err := hostreg.ResolveExecutable(cellar, override)
		if err != nil || got != override {
			t.Fatalf("got %q, %v; want the override %q", got, err, override)
		}
		other := filepath.Join(t.TempDir(), "copy"+exeSuffix())
		writeExecutable(t, other)
		if _, err := hostreg.ResolveExecutable(cellar, other); err == nil {
			t.Fatalf("an unrelated override passed")
		}
		if _, err := hostreg.ResolveExecutable(cellar, filepath.Join(t.TempDir(), "missing"+exeSuffix())); err == nil {
			t.Fatalf("a missing override passed")
		}
		if _, err := hostreg.ResolveExecutable(cellar, "relative/ssr"); err == nil {
			t.Fatalf("a relative override passed")
		}
	})

	t.Run("a file that is not executable is refused", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Windows has no execute bit")
		}
		file := filepath.Join(t.TempDir(), "ssr")
		if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := hostreg.ResolveExecutable(file, file); err == nil || !strings.Contains(err.Error(), "not executable") {
			t.Fatalf("err = %v, want not executable", err)
		}
	})
}
