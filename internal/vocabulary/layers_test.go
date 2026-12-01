package vocabulary

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUserLayerUsesXDGConfigHome(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	layer, err := UserLayer()
	if err != nil {
		t.Fatalf("UserLayer() error = %v", err)
	}
	want := filepath.Join(config, "sesame-street-reader", "vocabulary")
	if layer.Source != SourceUser || layer.Display != want {
		t.Fatalf("UserLayer() = %+v, want display %s", layer, want)
	}
}

func TestUserDirIgnoresARelativeXDGConfigHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "relative/config")
	// os.UserConfigDir rejects a relative $XDG_CONFIG_HOME where it reads it
	// (Linux and other Unix systems), and the XDG default applies there.
	base, err := os.UserConfigDir()
	if err != nil {
		base = filepath.Join(home, ".config")
	}
	dir, err := UserDir()
	if err != nil {
		t.Fatalf("UserDir() error = %v", err)
	}
	if want := filepath.Join(base, "sesame-street-reader", "vocabulary"); dir != want {
		t.Fatalf("UserDir() = %s, want %s: a relative XDG_CONFIG_HOME is ignored", dir, want)
	}
}

func TestUserLayerFallsBackToUserConfigDir(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	base, err := os.UserConfigDir()
	if err != nil {
		t.Skipf("no user config directory on this system: %v", err)
	}
	layer, err := UserLayer()
	if err != nil {
		t.Fatalf("UserLayer() error = %v", err)
	}
	want := filepath.Join(base, "sesame-street-reader", "vocabulary")
	if layer.Display != want || layer.Source != SourceUser {
		t.Fatalf("UserLayer() = %+v, want display %s", layer, want)
	}
}

func TestRepoLayerFindsNearestAncestor(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	rootSets := filepath.Join(root, ".sesame-street-reader", "vocabulary")
	nearSets := filepath.Join(root, "docs", ".sesame-street-reader", "vocabulary")
	for _, dir := range []string{rootSets, nearSets, filepath.Join(root, "docs", "guide")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name string
		from string
		want string
	}{
		{name: "document in the nearest directory", from: filepath.Join(root, "docs"), want: nearSets},
		{name: "document below the nearest directory", from: filepath.Join(root, "docs", "guide"), want: nearSets},
		{name: "document above the nearest directory", from: root, want: rootSets},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			layer, err := RepoLayer(tt.from)
			if err != nil {
				t.Fatalf("RepoLayer() error = %v", err)
			}
			if layer.Display != tt.want || layer.Source != SourceRepo {
				t.Fatalf("RepoLayer() = %+v, want display %s", layer, tt.want)
			}
		})
	}
}

func TestRepoLayerIgnoresAFileNamedVocabulary(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	sets := filepath.Join(base, ".sesame-street-reader", "vocabulary")
	if err := os.MkdirAll(sets, 0o755); err != nil {
		t.Fatal(err)
	}
	doc := filepath.Join(base, "docs")
	if err := os.MkdirAll(doc, 0o755); err != nil {
		t.Fatal(err)
	}
	// A file where the search expects a directory does not stop the climb.
	writeFile(t, doc, ".sesame-street-reader", "not a directory")
	layer, err := RepoLayer(doc)
	if err != nil {
		t.Fatalf("RepoLayer() error = %v, want the climb to continue", err)
	}
	if layer.Display != sets {
		t.Fatalf("RepoLayer() = %+v, want %s", layer, sets)
	}
}

func TestRepoLayerStopsAtTheRepoRoot(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	// A vocabulary above the repo root is outside the repo and is not used.
	writeFile(t, filepath.Join(base, ".sesame-street-reader", "vocabulary"), "team.toml", "")
	repo := filepath.Join(base, "repo")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	doc := filepath.Join(repo, "docs", "guide")
	if err := os.MkdirAll(doc, 0o755); err != nil {
		t.Fatal(err)
	}
	layer, err := RepoLayer(doc)
	if err != nil {
		t.Fatalf("RepoLayer() error = %v", err)
	}
	if layer.FS != nil {
		t.Fatalf("RepoLayer() = %+v, want none: the search stops at the repo root", layer)
	}

	// The repo root's own vocabulary is still found.
	own := filepath.Join(repo, ".sesame-street-reader", "vocabulary")
	writeFile(t, own, "team.toml", "")
	layer, err = RepoLayer(doc)
	if err != nil {
		t.Fatalf("RepoLayer() error = %v", err)
	}
	if layer.Display != own {
		t.Fatalf("RepoLayer() = %+v, want %s", layer, own)
	}
}
