package mcpserver_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

func callMeasure(t *testing.T, h *host, path string) string {
	t.Helper()
	args, err := json.Marshal(map[string]any{"name": "measure_document", "arguments": map[string]string{"path": path}})
	if err != nil {
		t.Fatal(err)
	}
	return h.call("tools/call", string(args), true)
}

// Access defaults to the startup directory. Every denial is a tool error that
// says how to recover, and none of them measures anything.
func TestAccessDefaultsToTheStartupDirectory(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "project")
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeDoc(t, dir, "doc.md", "One two three.\n")
	writeDoc(t, filepath.Join(dir, "sub"), "inner.md", "One two.\n")
	writeDoc(t, root, "outside.md", "One two three.\n")
	writeDoc(t, dir, "binary.md", "One\x00two.\n")
	writeDoc(t, dir, "latin1.md", "caf\xe9 au lait.\n")
	writeDoc(t, dir, "big.md", strings.Repeat("a", 1<<20+1))
	if runtime.GOOS != "windows" {
		if err := os.Symlink(filepath.Join(root, "outside.md"), filepath.Join(dir, "link.md")); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		name string
		path string
		want string // empty means success
	}{
		{"relative file", "doc.md", ""},
		{"nested relative file", filepath.Join("sub", "inner.md"), ""},
		{"absolute file inside", filepath.Join(dir, "doc.md"), ""},
		{"dot segments that stay inside", filepath.Join("sub", "..", "doc.md"), ""},
		{"parent escape", filepath.Join("..", "outside.md"), "outside the folder this server may read"},
		{"absolute path outside", filepath.Join(root, "outside.md"), "outside the folder this server may read"},
		{"missing parent escape", filepath.Join("..", "nope", "x.md"), "outside the folder this server may read"},
		{"missing file", "absent.md", "file not found: absent.md."},
		{"directory", "sub", "not a regular file"},
		{"empty path", "", "path is empty"},
		{"NUL byte", "binary.md", "not UTF-8 text"},
		{"invalid UTF-8", "latin1.md", "not UTF-8 text"},
		{"over 1 MiB", "big.md", "larger than 1 MiB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := startHost(t, dir, isolated(t), nil)
			response := callMeasure(t, h, tc.path)
			isError := gjson.Get(response, "result.isError").Bool()
			text := gjson.Get(response, "result.content.0.text").String()
			if tc.want == "" {
				if isError {
					t.Fatalf("want success, got %s", text)
				}
				return
			}
			if !isError || !strings.Contains(text, tc.want) {
				t.Fatalf("result = %s, want an error containing %q", response, tc.want)
			}
			if gjson.Get(response, "result.structuredContent").Exists() {
				t.Errorf("an error result carries structuredContent: %s", response)
			}
			assertJSONRPCOnly(t, h.stdout())
		})
	}

	t.Run("symlink out of the startup directory", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("symbolic links need privileges on Windows")
		}
		h := startHost(t, dir, isolated(t), nil)
		response := callMeasure(t, h, "link.md")
		if text := gjson.Get(response, "result.content.0.text").String(); !gjson.Get(response, "result.isError").Bool() || !strings.Contains(text, "outside the folder this server may read") {
			t.Fatalf("a link out of the startup directory was followed: %s", response)
		}
	})
}
