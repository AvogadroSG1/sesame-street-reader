package preferences_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

// boundedHome is an isolated user profile: an empty user config and a home
// directory that holds the tree, so the CLI's search ends at home and not at a
// shared temp folder. It returns the home directory and the Env for loads.
func boundedHome(t *testing.T) (home string, env hostenv.Env) {
	t.Helper()
	home = filepath.Join(t.TempDir(), "home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	env = hostenv.New(home, map[string]string{"XDG_CONFIG_HOME": t.TempDir(), "HOME": home, "USERPROFILE": home})
	return home, env
}

func openBound(t *testing.T, dir string) *grants.Bound {
	t.Helper()
	bound, err := grants.OpenBound(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(bound.Close)
	return bound
}

// The ceiling is inclusive: the search keeps every eligible folder up to it,
// applies them outermost first, and never looks at the parent. The CLI result
// for the same tree is the reference for what a wider grant would see.
func TestBoundedSearchStopsAtTheCeilingAndKeepsFoldersBelowIt(t *testing.T) {
	root, env := boundedHome(t)
	tree := filepath.Join(root, "tree")
	ceiling := filepath.Join(tree, "docs")
	deep := filepath.Join(ceiling, "sub")
	writeFile(t, projectPath(tree), "[targets]\nmax_sentence_length = 28\nmean_sentence_length = 20.0\n")
	writeFile(t, projectPath(ceiling), "[targets]\nmean_sentence_length = 18.0\n")
	writeFile(t, projectPath(deep), "[targets]\nmean_sentence_length = 11.0\n")
	writeFile(t, filepath.Join(deep, "doc.md"), "Hi.\n")

	loaded, shortened, err := preferences.LoadForPathBounded(env, openBound(t, ceiling), filepath.Join(deep, "doc.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !shortened {
		t.Error("the ceiling ended the search, but shortened is false")
	}
	requireTarget(t, loaded, "mean_sentence_length", 11.0, "project", projectPath(deep))
	if _, found := loaded.Get("max_sentence_length"); found {
		t.Error("a Target Value from above the ceiling was applied")
	}
	if got := len(loaded.Files); got != 2 {
		t.Errorf("files = %v, want the ceiling and the folder below it", loaded.Files)
	}

	// The CLI sees the parent too: the difference is what the notice explains.
	cli, err := preferences.LoadForPathIn(env, filepath.Join(deep, "doc.md"))
	if err != nil {
		t.Fatal(err)
	}
	requireTarget(t, cli, "max_sentence_length", int64(28), "project", projectPath(tree))
}

func TestBoundedSearchIsNotShortenedWhenAnEarlierRuleStopsIt(t *testing.T) {
	for _, tc := range []struct {
		name string
		prep func(t *testing.T, ceiling string)
	}{
		{"a Git root at the ceiling", func(t *testing.T, ceiling string) {
			writeFile(t, filepath.Join(ceiling, ".git", "HEAD"), "ref: refs/heads/main\n")
		}},
		{"a Git root below the ceiling", func(t *testing.T, ceiling string) {
			writeFile(t, filepath.Join(ceiling, "sub", ".git", "HEAD"), "ref: refs/heads/main\n")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, env := boundedHome(t)
			ceiling := filepath.Join(root, "tree", "docs")
			writeFile(t, filepath.Join(ceiling, "sub", "doc.md"), "Hi.\n")
			tc.prep(t, ceiling)
			_, shortened, err := preferences.LoadForPathBounded(env, openBound(t, ceiling), filepath.Join(ceiling, "sub", "doc.md"))
			if err != nil || shortened {
				t.Fatalf("shortened = %v, %v, want false: a normal rule stopped the search", shortened, err)
			}
		})
	}

	t.Run("the home directory is the ceiling", func(t *testing.T) {
		home, env := boundedHome(t)
		writeFile(t, filepath.Join(home, "doc.md"), "Hi.\n")
		loaded, shortened, err := preferences.LoadForPathBounded(env, openBound(t, home), filepath.Join(home, "doc.md"))
		if err != nil || shortened || len(loaded.Files) != 0 {
			t.Fatalf("files = %v, shortened = %v, %v, want the home exclusion to stop the search first", loaded.Files, shortened, err)
		}
	})
}

func TestBoundedSearchDocumentInsideTheCeilingFolderIsShortened(t *testing.T) {
	root, env := boundedHome(t)
	ceiling := filepath.Join(root, "tree")
	writeFile(t, filepath.Join(ceiling, "doc.md"), "Hi.\n")
	loaded, shortened, err := preferences.LoadForPathBounded(env, openBound(t, ceiling), filepath.Join(ceiling, "doc.md"))
	if err != nil || !shortened || len(loaded.Files) != 0 {
		t.Fatalf("files = %v, shortened = %v, %v", loaded.Files, shortened, err)
	}
}

// A project file reached through a link that leaves the granted folder is never
// read: absolute links and escaping relative links both fail.
func TestBoundedSearchDoesNotReadThroughLinksThatLeaveTheFolder(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need privileges on Windows")
	}
	for _, tc := range []struct {
		name   string
		target func(outside string) string
	}{
		{"absolute link", func(outside string) string { return outside }},
		{"escaping relative link", func(string) string { return filepath.Join("..", "..", "outside.toml") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, env := boundedHome(t)
			ceiling := filepath.Join(root, "tree")
			outside := filepath.Join(root, "outside.toml")
			writeFile(t, outside, "[targets]\nmax_sentence_length = 99\n")
			writeFile(t, filepath.Join(ceiling, "doc.md"), "Hi.\n")
			if err := os.MkdirAll(filepath.Join(ceiling, ".sesame-street-reader"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(tc.target(outside), filepath.Join(ceiling, ".sesame-street-reader", filename)); err != nil {
				t.Fatal(err)
			}
			loaded, _, err := preferences.LoadForPathBounded(env, openBound(t, ceiling), filepath.Join(ceiling, "doc.md"))
			if err == nil || !errors.Is(err, grants.ErrEscapes) {
				t.Fatalf("error = %v, want ErrEscapes", err)
			}
			if _, found := loaded.Get("max_sentence_length"); found {
				t.Error("the outside file was read")
			}
		})
	}
}

func TestBoundedSearchReadsLinksThatStayInside(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need privileges on Windows")
	}
	root, env := boundedHome(t)
	ceiling := filepath.Join(root, "tree")
	writeFile(t, filepath.Join(ceiling, "shared.toml"), "[targets]\nmax_sentence_length = 31\n")
	writeFile(t, filepath.Join(ceiling, "doc.md"), "Hi.\n")
	if err := os.MkdirAll(filepath.Join(ceiling, ".sesame-street-reader"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "shared.toml"), filepath.Join(ceiling, ".sesame-street-reader", filename)); err != nil {
		t.Fatal(err)
	}
	loaded, _, err := preferences.LoadForPathBounded(env, openBound(t, ceiling), filepath.Join(ceiling, "doc.md"))
	if err != nil {
		t.Fatal(err)
	}
	requireTarget(t, loaded, "max_sentence_length", int64(31), "project", projectPath(ceiling))
}

func TestBoundedSearchReportsAFileTooLargeOrNotRegular(t *testing.T) {
	root, env := boundedHome(t)
	ceiling := filepath.Join(root, "tree")
	writeFile(t, filepath.Join(ceiling, "doc.md"), "Hi.\n")
	writeFile(t, projectPath(ceiling), "[targets]\n"+strings.Repeat("# padding\n", 110000))
	if _, _, err := preferences.LoadForPathBounded(env, openBound(t, ceiling), filepath.Join(ceiling, "doc.md")); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("error = %v, want a size error", err)
	}
}
