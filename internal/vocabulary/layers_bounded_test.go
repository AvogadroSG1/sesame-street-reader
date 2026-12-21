package vocabulary

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
)

func boundedTree(t *testing.T) (ceiling string, bound *grants.Bound) {
	t.Helper()
	ceiling = filepath.Join(t.TempDir(), "tree", "docs")
	if err := os.MkdirAll(filepath.Join(ceiling, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	bound, err := grants.OpenBound(ceiling)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(bound.Close)
	return ceiling, bound
}

func writeSet(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("immutable = [\"Kubernetes\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The search checks the ceiling and never its parent. A set above the ceiling is
// not found, and the search says the ceiling alone ended it.
func TestRepoLayerBoundedStopsAtTheCeiling(t *testing.T) {
	ceiling, bound := boundedTree(t)
	writeSet(t, filepath.Join(filepath.Dir(ceiling), ".sesame-street-reader", "vocabulary"), "above.toml")
	layer, shortened, err := RepoLayerBounded(bound, filepath.Join(ceiling, "sub"))
	if err != nil || layer.FS != nil || !shortened {
		t.Fatalf("layer = %#v, shortened = %v, %v, want no layer and a shortened search", layer, shortened, err)
	}
}

func TestRepoLayerBoundedIsNotShortenedByAnEarlierStop(t *testing.T) {
	t.Run("a match at the ceiling", func(t *testing.T) {
		ceiling, bound := boundedTree(t)
		dir := filepath.Join(ceiling, ".sesame-street-reader", "vocabulary")
		writeSet(t, dir, "local.toml")
		layer, shortened, err := RepoLayerBounded(bound, filepath.Join(ceiling, "sub"))
		if err != nil || shortened || layer.Display != dir {
			t.Fatalf("layer = %#v, shortened = %v, %v, want the local layer", layer, shortened, err)
		}
		vocab, err := Load(layer)
		if err != nil || len(vocab.Sets()) != 1 || vocab.Sets()[0].Name != "local" {
			t.Fatalf("sets = %v, %v", vocab, err)
		}
	})
	t.Run("a Git root at the ceiling", func(t *testing.T) {
		ceiling, bound := boundedTree(t)
		if err := os.MkdirAll(filepath.Join(ceiling, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		layer, shortened, err := RepoLayerBounded(bound, filepath.Join(ceiling, "sub"))
		if err != nil || shortened || layer.FS != nil {
			t.Fatalf("layer = %#v, shortened = %v, %v, want a normal stop at the Git root", layer, shortened, err)
		}
	})
	t.Run("a Git root below the ceiling", func(t *testing.T) {
		ceiling, bound := boundedTree(t)
		if err := os.MkdirAll(filepath.Join(ceiling, "sub", ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, shortened, err := RepoLayerBounded(bound, filepath.Join(ceiling, "sub")); err != nil || shortened {
			t.Fatalf("shortened = %v, %v, want false", shortened, err)
		}
	})
}

func TestRepoLayerBoundedRefusesLinksThatLeaveTheFolder(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need privileges on Windows")
	}
	for _, tc := range []struct {
		name   string
		target func(outside string) string
	}{
		{"absolute link", func(outside string) string { return outside }},
		{"escaping relative link", func(string) string { return filepath.Join("..", "..", "..", "outside") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ceiling, bound := boundedTree(t)
			outside := filepath.Join(filepath.Dir(filepath.Dir(ceiling)), "outside")
			writeSet(t, outside, "secret.toml")
			if err := os.MkdirAll(filepath.Join(ceiling, ".sesame-street-reader"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(tc.target(outside), filepath.Join(ceiling, ".sesame-street-reader", "vocabulary")); err != nil {
				t.Fatal(err)
			}
			layer, _, err := RepoLayerBounded(bound, ceiling)
			if !errors.Is(err, grants.ErrEscapes) || layer.FS != nil {
				t.Fatalf("layer = %#v, error = %v, want ErrEscapes and no layer", layer, err)
			}
		})
	}
}

func TestRepoLayerBoundedRefusesASetFileThatLinksOut(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need privileges on Windows")
	}
	ceiling, bound := boundedTree(t)
	outside := filepath.Join(filepath.Dir(filepath.Dir(ceiling)), "secret.toml")
	if err := os.WriteFile(outside, []byte("immutable = [\"Leaked\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(ceiling, ".sesame-street-reader", "vocabulary")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "linked.toml")); err != nil {
		t.Fatal(err)
	}
	layer, _, err := RepoLayerBounded(bound, ceiling)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Load(layer); err == nil {
		t.Fatal("a Vocabulary Set was read through a link out of the folder")
	}
}

// S08: a .git entry that cannot be probed is an error, never an absent marker,
// so the search cannot run on into a parent project's Vocabulary Sets.
func TestRepoLayerBoundedReportsAnEscapingGitProbe(t *testing.T) {
	ceiling, bound := boundedTree(t)
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(ceiling, ".git")); err != nil {
		t.Skipf("links cannot be created here: %v", err)
	}
	_, _, err := RepoLayerBounded(bound, filepath.Join(ceiling, "sub"))
	if !errors.Is(err, grants.ErrEscapes) {
		t.Fatalf("RepoLayerBounded error = %v, want ErrEscapes from the .git probe", err)
	}
}
