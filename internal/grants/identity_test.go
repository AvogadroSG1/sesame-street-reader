package grants_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
)

// S03: the grant stays bound to the directory validated at startup.
func TestGrantStaysBoundToTheValidatedDirectory(t *testing.T) {
	base := t.TempDir()
	dir := mkdir(t, base, "docs")
	write(t, filepath.Join(dir, "original.md"), "original")
	other := mkdir(t, base, "other")
	write(t, filepath.Join(other, "secret.md"), "secret")
	set, err := grants.New(base, grants.Folders{ReadOnly: []string{dir}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.Close)
	defer set.Close()
	resolved, err := set.Resolve(filepath.Join(dir, "original.md"))
	if err != nil {
		t.Fatal(err)
	}
	// Swap the folder for another one after startup.
	moved := filepath.Join(base, "moved")
	if err := os.Rename(dir, moved); err != nil {
		t.Skipf("cannot rename an open folder here: %v", err)
	}
	if err := os.Rename(other, dir); err != nil {
		t.Fatal(err)
	}
	bound, err := resolved.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer bound.Close()
	if _, err := bound.ReadFile(filepath.Join(dir, "secret.md"), 100); err == nil {
		t.Fatal("the replaced directory was read through the grant")
	}
	data, err := bound.ReadFile(filepath.Join(dir, "original.md"), 100)
	if err != nil || string(data) != "original" {
		t.Fatalf("ReadFile = %q, %v, want the originally granted directory", data, err)
	}
}

// S04: a read-only child applies under every accepted spelling of a writable parent.
func TestReadOnlyChildAppliesUnderAParentAlias(t *testing.T) {
	base := t.TempDir()
	real := mkdir(t, base, "real")
	docs := mkdir(t, real, "docs")
	alias := filepath.Join(base, "alias")
	link(t, real, alias)
	set, err := grants.New(base, grants.Folders{Writable: []string{alias}, ReadOnly: []string{docs}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.Close)
	defer set.Close()
	for _, path := range []string{
		filepath.Join(alias, "docs", "x.md"),
		filepath.Join(real, "docs", "x.md"),
		filepath.Join(alias, "docs"),
	} {
		resolved, err := set.Resolve(path)
		if err != nil {
			t.Fatalf("Resolve(%s): %v", path, err)
		}
		if resolved.Writable {
			t.Errorf("Resolve(%s) = %#v, want the read-only child to govern", path, resolved)
		}
	}
	resolved, err := set.Resolve(filepath.Join(alias, "app", "x.md"))
	if err != nil || !resolved.Writable {
		t.Errorf("sibling = %#v, %v, want writable", resolved, err)
	}
}

// S06: a link followed by ".." must not be cleaned into another directory.
func TestEntryWithDotDotAfterALinkIsRejected(t *testing.T) {
	base := t.TempDir()
	deep := mkdir(t, base, "a", "b")
	narrow := mkdir(t, base, "narrow")
	link(t, deep, filepath.Join(narrow, "link"))
	entry := filepath.Join(narrow, "link") + string(filepath.Separator) + ".."
	// The OS resolves link/.. to a; Clean yields narrow.
	if escaped, err := grants.New(base, grants.Folders{Writable: []string{entry}}); !errors.Is(err, grants.ErrInvalid) {
		if escaped != nil {
			escaped.Close()
		}
		t.Fatalf("New = %v, want ErrInvalid", err)
	}
	if _, err := grants.CleanFolder(entry); !errors.Is(err, grants.ErrInvalid) {
		t.Fatalf("CleanFolder = %v, want ErrInvalid", err)
	}
	plain := filepath.Join(base, "a", "..", "narrow")
	got, err := grants.CleanFolder(plain)
	if err != nil || got != narrow {
		t.Fatalf("CleanFolder(%s) = %q, %v, want %q", plain, got, err, narrow)
	}
	cleaned, err := grants.New(base, grants.Folders{ReadOnly: []string{plain}})
	if err != nil {
		t.Fatalf("plain dot-dot entry rejected: %v", err)
	}
	t.Cleanup(cleaned.Close)
}

// Q02: the identity returned with the bytes is the identity of the file read.
func TestReadFileInfoReturnsTheIdentityOfTheFileRead(t *testing.T) {
	dir := mkdir(t, t.TempDir(), "docs")
	path := filepath.Join(dir, "a.md")
	write(t, path, "old")
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	set, err := grants.New(dir, grants.Folders{ReadOnly: []string{dir}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.Close)
	defer set.Close()
	resolved, err := set.Resolve(path)
	if err != nil {
		t.Fatal(err)
	}
	bound, err := resolved.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer bound.Close()
	data, info, err := bound.ReadFileInfo(path, 100)
	if err != nil || string(data) != "old" || !os.SameFile(info, before) {
		t.Fatalf("ReadFileInfo = %q, %v, %v", data, info, err)
	}
	// Replace the file; the earlier identity must differ from the new file.
	write(t, path+".new", "new")
	if err := os.Rename(path+".new", path); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(info, after) {
		t.Fatal("the identity of the old contents matches the replacement")
	}
}
