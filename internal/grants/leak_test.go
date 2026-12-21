package grants_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
)

// descriptorsOf counts this process's descriptors that name dir. It returns -1
// where /proc is absent.
func descriptorsOf(t *testing.T, dir string) int {
	t.Helper()
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		return -1
	}
	want, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, entry := range entries {
		if target, err := os.Readlink(filepath.Join("/proc/self/fd", entry.Name())); err == nil && target == want {
			count++
		}
	}
	return count
}

// A launch that fails on a later folder must not leave the earlier folders
// open. On Windows an open folder cannot be removed, so the removal proves the
// release there; on Linux the descriptor count does.
func TestFailedNewLeavesNoFolderOpen(t *testing.T) {
	root := t.TempDir()
	first := mkdir(t, root, "first")
	for name, folders := range map[string]grants.Folders{
		"missing second folder": {ReadOnly: []string{first, filepath.Join(root, "absent")}},
		"folder in both lists":  {ReadOnly: []string{first}, Writable: []string{first}},
	} {
		t.Run(name, func(t *testing.T) {
			set, err := grants.New(root, folders)
			if err == nil {
				set.Close()
				t.Fatal("New accepted an invalid launch")
			}
			if got := descriptorsOf(t, first); got > 0 {
				t.Errorf("%d descriptors still hold %s after a failed New", got, first)
			}
		})
	}
	if err := os.RemoveAll(first); err != nil {
		t.Fatalf("a failed New left the first folder open: %v", err)
	}
}

// Close releases every folder and may be repeated.
func TestCloseReleasesEveryFolderAndRepeats(t *testing.T) {
	root := t.TempDir()
	one, two := mkdir(t, root, "one"), mkdir(t, root, "two")
	set, err := grants.New(root, grants.Folders{ReadOnly: []string{one}, Writable: []string{two}})
	if err != nil {
		t.Fatal(err)
	}
	set.Close()
	set.Close()
	for _, dir := range []string{one, two} {
		if got := descriptorsOf(t, dir); got > 0 {
			t.Errorf("%d descriptors still hold %s after Close", got, dir)
		}
		if err := os.RemoveAll(dir); err != nil {
			t.Errorf("remove %s after Close: %v", dir, err)
		}
	}
}
