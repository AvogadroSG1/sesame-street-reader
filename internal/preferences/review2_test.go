package preferences

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Q02: a file replaced after it was read is a lost update the commit refuses.
func TestCommitRefusesAFileReplacedAfterItWasRead(t *testing.T) {
	w := newEditWorld(t)
	file := filepath.Join(w.project, ".sesame-street-reader", filename)
	put(t, file, "[targets]\nmtld = 40.0\n")
	afterProjectRead = func() {
		put(t, file+".new", "[targets]\nmtld = 99.0\n")
		if err := os.Rename(file+".new", file); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { afterProjectRead = func() {} })
	pending, err := PlanProject(w.env, w.bound, w.project, mustEdit(t, map[string]any{"mean_sentence_length": 15.0}))
	if err != nil {
		t.Fatal(err)
	}
	if err := pending.Commit(); err == nil || !strings.Contains(err.Error(), "changed during update") {
		t.Fatalf("Commit = %v, want a changed-during-update refusal", err)
	}
	data, _ := os.ReadFile(file)
	if string(data) != "[targets]\nmtld = 99.0\n" {
		t.Errorf("the concurrent replacement was overwritten: %q", data)
	}
}

// Q03: a rollback removes only folders this edit created. A folder another
// process made first stays.
func TestRollbackKeepsAFolderAnotherProcessCreated(t *testing.T) {
	w := newEditWorld(t)
	config := filepath.Join(w.root, "config")
	pending, err := PlanUser(w.env, mustEdit(t, map[string]any{"mtld": 50.0}))
	if err != nil {
		t.Fatal(err)
	}
	injected := errors.New("disk full")
	commitFault = func(step string) error {
		switch step {
		case "mkdir:" + config:
			// Another process wins the race for the outer folder.
			if err := os.Mkdir(config, 0o755); err != nil {
				t.Fatal(err)
			}
		case "write":
			return injected
		}
		return nil
	}
	t.Cleanup(func() { commitFault = nil })
	if err := pending.Commit(); !errors.Is(err, injected) {
		t.Fatalf("Commit = %v, want the injected failure", err)
	}
	if info, err := os.Stat(config); err != nil || !info.IsDir() {
		t.Fatalf("the folder another process created was removed: %v", err)
	}
	if _, err := os.Stat(filepath.Dir(w.userFile(t))); !os.IsNotExist(err) {
		t.Errorf("the folder this edit created remains: %v", err)
	}
}

// A folder replaced after this edit created it is not removed.
func TestRollbackSkipsAFolderThatIsNoLongerTheOneCreated(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "made")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if now, _ := os.Lstat(dir); os.SameFile(now, info) {
		t.Skip("the file system reused the identity of the removed folder")
	}
	rollBack(diskOps{}, []madeFolder{{path: dir, info: info}})
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("a folder with another identity was removed: %v", err)
	}
}
