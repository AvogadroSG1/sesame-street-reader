package mcpserver_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
)

// Decision 14: containment holds even if the path changes after validation.
// The server keeps serving the directory it validated at launch, so a
// replacement at the same path supplies no settings.
func TestReplacedGrantDirectoryDoesNotSupplySettings(t *testing.T) {
	_, runbooks, vars := project(t, nil)
	home := vars["HOME"]
	h, _ := grantHost(t, home, grants.Folders{ReadOnly: []string{runbooks}}, vars)
	moved := runbooks + ".moved"
	if err := os.Rename(runbooks, moved); err != nil {
		t.Skipf("cannot rename an open directory here: %v", err)
	}
	writeTree(t, runbooks, map[string]string{
		".sesame-street-reader/cogload-preferences.toml": "[targets]\nmean_sentence_length = 5.0\n",
		"doc.md": settingsDoc,
	})

	response := callMeasureWith(t, h, map[string]any{"path": filepath.Join(runbooks, "doc.md")})
	requireMeasured(t, response)
	targets := gjson.Get(response, "result.structuredContent.document.targets")
	if got := targets.Get("mean_sentence_length.target").Float(); got != 11 {
		t.Errorf("measure_document mean_sentence_length target = %v, want 11 from the validated directory (targets: %s)", got, targets.Raw)
	}

	listed := callTool(t, h, true, "list_target_values", map[string]any{"path": filepath.Join(runbooks, "doc.md")})
	requireListed(t, listed)
	if got := gjson.Get(listed, "result.structuredContent.targets.mean_sentence_length.value").Float(); got != 11 {
		t.Errorf("list_target_values mean_sentence_length = %v, want 11 from the validated directory", got)
	}
}

// openDescriptorsOf counts this process's descriptors that name dir. It needs
// /proc, so it returns -1 elsewhere.
func openDescriptorsOf(t *testing.T, dir string) int {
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

// The server owns the grant set it is given and the default one it builds. Close
// releases the folder handles in both cases.
func TestServerCloseReleasesGrantRoots(t *testing.T) {
	for _, tc := range []struct {
		name    string
		granted bool
	}{
		{"explicit grants", true},
		{"default grants", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if openDescriptorsOf(t, dir) < 0 {
				t.Skip("no /proc/self/fd on this platform")
			}
			cfg := mcpserver.Config{StartDir: dir, Env: hostenv.New(dir, map[string]string{"HOME": dir})}
			if tc.granted {
				set, err := grants.New(dir, grants.Folders{ReadOnly: []string{dir}})
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(set.Close)
				cfg.Grants = set
			}
			server := mcpserver.New(cfg)
			if got := openDescriptorsOf(t, dir); got == 0 {
				t.Fatalf("no descriptor holds %s while the server is open", dir)
			}
			server.Close()
			server.Close()
			if got := openDescriptorsOf(t, dir); got != 0 {
				t.Errorf("%d descriptors still hold %s after Close", got, dir)
			}
		})
	}
}
