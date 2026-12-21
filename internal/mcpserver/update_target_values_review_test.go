package mcpserver_test

import (
	"path/filepath"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
)

// S05: a writable project whose preferences folder is a nested read-only grant
// is not written, and no temporary file is created there.
func TestUpdateRefusesAReadOnlyPreferencesFolderInsideAWritableProject(t *testing.T) {
	home, proj, vars := editTree(t)
	hidden := filepath.Join(proj, ".sesame-street-reader")
	h, _ := grantHost(t, home, grants.Folders{Writable: []string{proj}, ReadOnly: []string{hidden}}, vars)
	before := snapshotTree(t, home)
	response := callUpdate(t, h, true, map[string]any{"scope": "project", "directory": proj, "set": map[string]any{"mtld": 50}})
	requireEditError(t, response, "outside every folder this server may write", "--writable")
	requireUnchanged(t, before, home)
}

// S07: an explicitly empty directory is not the same as omitting it.
func TestUpdateRejectsAnEmptyDirectoryForUserScope(t *testing.T) {
	home, proj, vars := editTree(t)
	h, _ := grantHost(t, home, grants.Folders{Writable: []string{proj}}, vars)
	before := snapshotTree(t, home)
	response := callUpdate(t, h, true, map[string]any{"scope": "user", "directory": "", "set": map[string]any{"mtld": 50}})
	requireEditError(t, response, "directory is not allowed with scope user", "Omit directory")
	requireUnchanged(t, before, home)
}
