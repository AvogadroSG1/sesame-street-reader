package grants_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
)

func mkdir(t *testing.T, parts ...string) string {
	t.Helper()
	dir := filepath.Join(parts...)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func link(t *testing.T, target, name string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need privileges on Windows")
	}
	if err := os.Symlink(target, name); err != nil {
		t.Fatal(err)
	}
}

func TestNewDefaultsToTheStartupDirectoryReadOnly(t *testing.T) {
	start := t.TempDir()
	set, err := grants.New(start, grants.Folders{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.Close)
	got := set.Grants()
	if len(got) != 1 || got[0].Dir != filepath.Clean(start) || got[0].Writable {
		t.Fatalf("grants = %#v, want the startup directory read-only", got)
	}
}

func TestExplicitGrantsReplaceTheDefault(t *testing.T) {
	root := t.TempDir()
	start, other := mkdir(t, root, "start"), mkdir(t, root, "other")
	set, err := grants.New(start, grants.Folders{Writable: []string{other}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.Close)
	if _, err := set.Resolve(filepath.Join(start, "doc.md")); !errors.Is(err, grants.ErrOutside) {
		t.Errorf("the startup directory still grants access: %v", err)
	}
	if resolved, err := set.Resolve(filepath.Join(other, "doc.md")); err != nil || !resolved.Writable {
		t.Errorf("writable folder = %#v, %v", resolved, err)
	}
}

func TestNewRejectsAnInvalidEntryWithoutFallingBack(t *testing.T) {
	root := t.TempDir()
	dir := mkdir(t, root, "dir")
	write(t, filepath.Join(root, "file.md"), "x")
	for _, tc := range []struct {
		name    string
		folders grants.Folders
		want    string
	}{
		{"missing folder", grants.Folders{ReadOnly: []string{filepath.Join(root, "absent")}}, "cannot be used"},
		{"a file", grants.Folders{ReadOnly: []string{filepath.Join(root, "file.md")}}, "not a directory"},
		{"relative path", grants.Folders{ReadOnly: []string{"docs"}}, "not an absolute path"},
		{"empty string", grants.Folders{Writable: []string{""}}, "empty"},
		{"unresolved placeholder", grants.Folders{ReadOnly: []string{"${user_config.read_only}"}}, "placeholder"},
		{"in both lists", grants.Folders{ReadOnly: []string{dir}, Writable: []string{dir}}, "both"},
		{"valid then invalid", grants.Folders{ReadOnly: []string{dir, filepath.Join(root, "absent")}}, "cannot be used"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			set, err := grants.New(root, tc.folders)
			if err == nil || !errors.Is(err, grants.ErrInvalid) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want ErrInvalid containing %q", err, tc.want)
			}
			if set != nil {
				t.Errorf("an invalid launch returned grants %#v", set.Grants())
			}
		})
	}
}

func TestSpellingsOfOneFolderCountOnce(t *testing.T) {
	root := t.TempDir()
	dir := mkdir(t, root, "docs")
	alias := filepath.Join(root, "alias")
	link(t, dir, alias)
	set, err := grants.New(root, grants.Folders{ReadOnly: []string{dir, alias, dir + string(filepath.Separator)}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.Close)
	if got := len(set.Grants()); got != 1 {
		t.Errorf("grants = %d, want 1 for one folder: %#v", got, set.Grants())
	}
	if both, err := grants.New(root, grants.Folders{ReadOnly: []string{dir}, Writable: []string{alias}}); err == nil {
		both.Close()
		t.Error("two spellings of one folder in different lists were accepted")
	}
}

// Decision 14's example: writes on /repo, read-only /repo/docs. The most
// specific folder governs.
func TestMostSpecificGrantGoverns(t *testing.T) {
	root := t.TempDir()
	repo := mkdir(t, root, "repo")
	docs := mkdir(t, repo, "docs")
	mkdir(t, repo, "app")
	mkdir(t, root, "repo-copy")
	set, err := grants.New(root, grants.Folders{Writable: []string{repo}, ReadOnly: []string{docs}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.Close)
	for _, tc := range []struct {
		name     string
		path     string
		wantDir  string
		writable bool
		outside  bool
	}{
		{"nested read-only", filepath.Join(docs, "guide.md"), docs, false, false},
		{"the nested folder itself", docs, docs, false, false},
		{"sibling under the writable grant", filepath.Join(repo, "app"), repo, true, false},
		{"sibling that shares a prefix", filepath.Join(root, "repo-copy", "guide.md"), "", false, true},
		{"parent of the grant", root, "", false, true},
		{"dot segments leave the grant", filepath.Join(repo, "docs", "..", "..", "x.md"), "", false, true},
		{"dot segments stay inside", filepath.Join(docs, "..", "app", "x.md"), repo, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resolved, err := set.Resolve(tc.path)
			if tc.outside {
				if !errors.Is(err, grants.ErrOutside) {
					t.Fatalf("Resolve = %#v, %v, want ErrOutside", resolved, err)
				}
				return
			}
			if err != nil || resolved.Dir != tc.wantDir || resolved.Writable != tc.writable {
				t.Fatalf("Resolve = %#v, %v, want governing folder %s writable=%v", resolved, err, tc.wantDir, tc.writable)
			}
		})
	}
}

func TestResolveAcceptsTheLinkResolvedSpellingOfAGrant(t *testing.T) {
	root := t.TempDir()
	real := mkdir(t, root, "real")
	alias := filepath.Join(root, "alias")
	link(t, real, alias)
	set, err := grants.New(root, grants.Folders{ReadOnly: []string{alias}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.Close)
	for _, path := range []string{filepath.Join(alias, "a.md"), filepath.Join(real, "a.md")} {
		if _, err := set.Resolve(path); err != nil {
			t.Errorf("Resolve(%s) = %v, want it inside the grant", path, err)
		}
	}
}

func TestBoundReadFile(t *testing.T) {
	root := t.TempDir()
	grant := mkdir(t, root, "grant")
	mkdir(t, grant, "sub")
	outside := filepath.Join(root, "outside.md")
	write(t, outside, "secret")
	write(t, filepath.Join(grant, "sub", "in.md"), "inside")
	write(t, filepath.Join(grant, "exact.md"), strings.Repeat("a", 16))
	write(t, filepath.Join(grant, "over.md"), strings.Repeat("a", 17))
	bound, err := grants.OpenBound(grant)
	if err != nil {
		t.Fatal(err)
	}
	defer bound.Close()

	if data, err := bound.ReadFile(filepath.Join(grant, "sub", "in.md"), 16); err != nil || string(data) != "inside" {
		t.Errorf("read inside = %q, %v", data, err)
	}
	if data, err := bound.ReadFile(filepath.Join(grant, "exact.md"), 16); err != nil || len(data) != 16 {
		t.Errorf("a file of exactly the limit = %d bytes, %v, want it accepted", len(data), err)
	}
	if _, err := bound.ReadFile(filepath.Join(grant, "over.md"), 16); !errors.Is(err, grants.ErrTooLarge) {
		t.Errorf("one byte over the limit: %v, want ErrTooLarge", err)
	}
	if _, err := bound.ReadFile(filepath.Join(grant, "sub"), 16); !errors.Is(err, grants.ErrNotRegular) {
		t.Errorf("a directory: %v, want ErrNotRegular", err)
	}
	if _, err := bound.ReadFile(filepath.Join(grant, "nope.md"), 16); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a missing file: %v, want ErrNotExist", err)
	}
	if _, err := bound.ReadFile(outside, 16); !errors.Is(err, grants.ErrEscapes) {
		t.Errorf("a path outside the folder: %v, want ErrEscapes", err)
	}
	if runtime.GOOS == "windows" {
		return
	}
	link(t, filepath.Join("sub", "in.md"), filepath.Join(grant, "rel.md"))
	link(t, "../outside.md", filepath.Join(grant, "escape.md"))
	link(t, outside, filepath.Join(grant, "absolute-out.md"))
	link(t, filepath.Join(grant, "sub", "in.md"), filepath.Join(grant, "absolute-in.md"))
	link(t, "loop.md", filepath.Join(grant, "loop.md"))
	if data, err := bound.ReadFile(filepath.Join(grant, "rel.md"), 16); err != nil || string(data) != "inside" {
		t.Errorf("a relative link that stays inside = %q, %v, want it followed", data, err)
	}
	for _, name := range []string{"escape.md", "absolute-out.md", "absolute-in.md"} {
		if data, err := bound.ReadFile(filepath.Join(grant, name), 16); !errors.Is(err, grants.ErrEscapes) || bytes.Contains(data, []byte("secret")) {
			t.Errorf("%s = %q, %v, want ErrEscapes and no secret", name, data, err)
		}
	}
	if _, err := bound.ReadFile(filepath.Join(grant, "loop.md"), 16); err == nil {
		t.Error("a link loop was read")
	}
}

func TestBoundIsTheCeilingOfASearch(t *testing.T) {
	grant := t.TempDir()
	bound, err := grants.OpenBound(grant)
	if err != nil {
		t.Fatal(err)
	}
	defer bound.Close()
	if !bound.IsCeiling(grant) || bound.IsCeiling(filepath.Join(grant, "sub")) || bound.IsCeiling(filepath.Dir(grant)) {
		t.Error("only the folder itself is the ceiling")
	}
}

func TestResolvePrefersTheDeeperGrantOverTheFilesystemRoot(t *testing.T) {
	root := string(filepath.Separator)
	if vol := filepath.VolumeName(os.TempDir()); vol != "" {
		root = vol + root
	}
	docs := mkdir(t, t.TempDir(), "docs")
	if filepath.VolumeName(docs) != filepath.VolumeName(root) {
		t.Skip("temporary folder is not on the root's volume")
	}
	// A one-level folder under the root.
	top := filepath.Join(root, "ssr-grants-depth-test")
	if err := os.Mkdir(top, 0o755); err != nil {
		t.Skipf("cannot create a folder under the root: %v", err)
	}
	t.Cleanup(func() { _ = os.Remove(top) })
	set, err := grants.New(root, grants.Folders{ReadOnly: []string{root}, Writable: []string{top}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.Close)
	got, err := set.Resolve(filepath.Join(top, "file.md"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Dir != top || !got.Writable {
		t.Fatalf("resolved %#v, want the writable %s grant", got, top)
	}
}

func TestBothSpellingsOfOneGrantedFolderResolve(t *testing.T) {
	root := t.TempDir()
	real := mkdir(t, root, "real")
	one, two := filepath.Join(root, "one"), filepath.Join(root, "two")
	link(t, real, one)
	link(t, real, two)
	set, err := grants.New(root, grants.Folders{ReadOnly: []string{one, two}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.Close)
	for _, dir := range []string{one, two} {
		if _, err := set.Resolve(filepath.Join(dir, "doc.md")); err != nil {
			t.Errorf("Resolve under %s: %v", dir, err)
		}
	}
}

func TestWritableAnywhereSetAndBound(t *testing.T) {
	start := t.TempDir()
	other := t.TempDir()
	sub := mkdir(t, other, "sub")
	doc := filepath.Join(sub, "doc.md")
	write(t, doc, "anywhere")
	write(t, filepath.Join(other, "over.md"), strings.Repeat("x", 17))

	// Defensive mutual exclusion in New.
	for _, bad := range []grants.Folders{
		{WritableAnywhere: true, ReadOnly: []string{start}},
		{WritableAnywhere: true, Writable: []string{start}},
	} {
		if _, err := grants.New(start, bad); !errors.Is(err, grants.ErrInvalid) {
			t.Fatalf("New(%+v) = %v, want ErrInvalid", bad, err)
		}
	}

	set, err := grants.New(start, grants.Folders{WritableAnywhere: true})
	if err != nil {
		t.Fatalf("New anywhere: %v", err)
	}
	t.Cleanup(set.Close)
	if !set.Anywhere() {
		t.Fatal("set.Anywhere() = false, want true")
	}
	if len(set.Grants()) != 0 {
		t.Errorf("set.Grants() = %v, want empty", set.Grants())
	}

	if _, err := set.Resolve("relative/path.md"); !errors.Is(err, grants.ErrOutside) {
		t.Errorf("Resolve relative = %v, want ErrOutside", err)
	}
	resolved, err := set.Resolve(doc)
	if err != nil {
		t.Fatalf("Resolve(%s): %v", doc, err)
	}
	if resolved.Abs != filepath.Clean(doc) || !resolved.Writable || resolved.Dir != "" || resolved.Rel != "" {
		t.Fatalf("resolved = %#v, want Abs=%q Writable=true empty Dir/Rel", resolved, filepath.Clean(doc))
	}

	bound, err := resolved.Open()
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer bound.Close()
	if !bound.IsAnywhere() {
		t.Fatal("bound.IsAnywhere() = false, want true")
	}
	if bound.IsCeiling(other) || bound.IsCeiling(string(filepath.Separator)) || bound.IsCeiling("") {
		t.Error("anywhere Bound must never report a ceiling")
	}

	data, info, err := bound.ReadFileInfo(doc, 16)
	if err != nil || string(data) != "anywhere" || !info.Mode().IsRegular() {
		t.Fatalf("ReadFileInfo = %q, %v, %v", data, info, err)
	}
	if _, err := bound.ReadFile(filepath.Join(other, "over.md"), 16); !errors.Is(err, grants.ErrTooLarge) {
		t.Errorf("over limit = %v, want ErrTooLarge", err)
	}
	if _, err := bound.ReadFile(sub, 16); !errors.Is(err, grants.ErrNotRegular) {
		t.Errorf("directory = %v, want ErrNotRegular", err)
	}
	if _, err := bound.ReadFile("relative.md", 16); !errors.Is(err, grants.ErrEscapes) {
		t.Errorf("relative ReadFile = %v, want ErrEscapes", err)
	}
	if _, err := bound.Stat("relative.md"); !errors.Is(err, grants.ErrEscapes) {
		t.Errorf("relative Stat = %v, want ErrEscapes", err)
	}
	if _, err := bound.Lstat("relative.md"); !errors.Is(err, grants.ErrEscapes) {
		t.Errorf("relative Lstat = %v, want ErrEscapes", err)
	}

	subFS, err := bound.Sub(sub)
	if err != nil {
		t.Fatalf("Sub: %v", err)
	}
	if fsData, err := fs.ReadFile(subFS, "doc.md"); err != nil || string(fsData) != "anywhere" {
		t.Errorf("Sub ReadFile = %q, %v", fsData, err)
	}

	createdDir := filepath.Join(other, "created")
	if err := bound.Mkdir(createdDir, 0o755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	tmpPath := filepath.Join(createdDir, "tmp.txt")
	dstPath := filepath.Join(createdDir, "dst.txt")
	f, err := bound.Create(tmpPath, 0o644)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := f.WriteString("hello"); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := bound.Rename(tmpPath, dstPath); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	if got, err := bound.ReadFile(dstPath, 16); err != nil || string(got) != "hello" {
		t.Fatalf("after Rename ReadFile = %q, %v", got, err)
	}
	if err := bound.Remove(dstPath); err != nil {
		t.Fatalf("Remove file: %v", err)
	}
	if _, err := bound.Lstat(dstPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Lstat after Remove = %v, want ErrNotExist", err)
	}
}
