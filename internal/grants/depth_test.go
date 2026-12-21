package grants

import (
	"path/filepath"
	"testing"
)

func TestDepthRanksTheRootBelowAFolder(t *testing.T) {
	sep := string(filepath.Separator)
	vol := filepath.VolumeName(filepath.Join(sep, "x"))
	root := vol + sep
	if depth(root) >= depth(filepath.Join(root, "docs")) {
		t.Fatalf("depth(%q)=%d is not below depth(%q)=%d", root, depth(root), filepath.Join(root, "docs"), depth(filepath.Join(root, "docs")))
	}
}
