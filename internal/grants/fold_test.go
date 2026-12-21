package grants

import (
	"path/filepath"
	"testing"
)

func TestWithinFoldComparesComponentsIgnoringCase(t *testing.T) {
	sep := string(filepath.Separator)
	base := sep + filepath.Join("Repo", "docs")
	if rel, ok := withinFold(base, sep+filepath.Join("repo", "DOCS", "x.md"), true); !ok || rel != "x.md" {
		t.Errorf("withinFold = %q, %v, want x.md", rel, ok)
	}
	if _, ok := withinFold(base, sep+filepath.Join("repo", "DOCS", "x.md"), false); ok {
		t.Error("case folded on a case-sensitive grant")
	}
	if _, ok := withinFold(base, sep+filepath.Join("repo", "docs-copy"), true); ok {
		t.Error("a prefix sibling matched")
	}
}

// S04 on a case-insensitive volume: the parent spelled in another case still
// meets the read-only child.
func TestReadOnlyChildAppliesUnderAlternateCase(t *testing.T) {
	sep := string(filepath.Separator)
	parent := sep + filepath.Join("repo")
	child := sep + filepath.Join("repo", "docs")
	set := &Set{grants: []Grant{
		{Dir: parent, Real: parent, Writable: true, fold: true},
		{Dir: child, Real: child, Writable: false, fold: true},
	}}
	got, err := set.Resolve(sep + filepath.Join("REPO", "docs", "x.md"))
	if err != nil || got.Writable {
		t.Fatalf("Resolve = %#v, %v, want the read-only child", got, err)
	}
	got, err = set.Resolve(sep + filepath.Join("REPO", "app", "x.md"))
	if err != nil || !got.Writable {
		t.Fatalf("Resolve = %#v, %v, want the writable parent", got, err)
	}
}

func TestFoldsCaseIsFalseOnADistinctDirectory(t *testing.T) {
	dir := t.TempDir()
	if foldsCase(filepath.Join(dir, "nothing-here")) {
		t.Error("a missing folder was reported case-insensitive")
	}
}
