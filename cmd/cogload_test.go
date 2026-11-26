package cmd

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// executeCogload executes a fresh cogload command so flag state never leaks between
// cases. It returns stdout and the Execute error.
func executeCogload(t *testing.T, args ...string) (string, error) {
	t.Helper()
	command := newCogloadCommand()
	var stdout bytes.Buffer
	command.SetOut(&stdout)
	command.SetErr(&stdout)
	command.SetArgs(args)
	err := command.Execute()
	return stdout.String(), err
}

func TestCogloadTableShowsDocumentAndSections(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "doc.md", "Intro words.\n\n# Alpha\n\nAlpha words here.\n")
	out, err := executeCogload(t, path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	want := "Document words: 5, sentences: 2\n\n" +
		"LINE  WORDS  SENTENCES  SECTION\n" +
		"   1      2          1  (untitled)\n" +
		"   3      3          1  Alpha\n"
	if out != want {
		t.Fatalf("table = %q, want %q", out, want)
	}
}

func TestCogloadJSONIsOneObject(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "doc.md", "# Alpha\n\n- one two\n")
	out, err := executeCogload(t, "--json", path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	var got struct {
		Document struct {
			Words     int `json:"words"`
			Sentences int `json:"sentences"`
		} `json:"document"`
		Sections []struct {
			Title     string `json:"title"`
			Line      int    `json:"line"`
			Sentences int    `json:"sentences"`
			Words     int    `json:"words"`
		} `json:"sections"`
		Blocks []struct {
			Line    int    `json:"line"`
			Kind    string `json:"kind"`
			Section int    `json:"section"`
			Words   int    `json:"words"`
		} `json:"blocks"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	if got.Document.Words != 2 || got.Document.Sentences != 1 {
		t.Errorf("document = %+v, want 2 words and 1 sentence", got.Document)
	}
	if len(got.Sections) != 1 || got.Sections[0].Title != "Alpha" || got.Sections[0].Line != 1 ||
		got.Sections[0].Words != 2 || got.Sections[0].Sentences != 1 {
		t.Errorf("sections = %+v, want one Alpha section at line 1 with 2 words and 1 sentence", got.Sections)
	}
	if len(got.Blocks) != 1 || got.Blocks[0].Kind != "list_item" || got.Blocks[0].Line != 3 || got.Blocks[0].Section != 0 {
		t.Errorf("blocks = %+v, want one list_item at line 3 in section 0", got.Blocks)
	}
}

func TestCogloadJSONPrintsEmptyListsAsArrays(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "empty.md", "# Only a heading\n")
	out, err := executeCogload(t, "--json", path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	if !strings.Contains(out, `"blocks": []`) {
		t.Fatalf("output has no empty blocks array:\n%s", out)
	}
}

func TestCogloadRequiresExactlyOneFile(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "doc.md", "Words.\n")
	tests := []struct {
		name string
		args []string
	}{
		{name: "no file", args: nil},
		{name: "two files", args: []string{path, path}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := executeCogload(t, tt.args...)
			if err == nil {
				t.Fatal("cogload error = nil, want usage error")
			}
			if got := ExitCode(err); got != exitUsage {
				t.Fatalf("ExitCode() = %d, want %d (err: %v)", got, exitUsage, err)
			}
		})
	}
}

func TestCogloadRuntimeErrorsNameTheFile(t *testing.T) {
	t.Parallel()
	invalid := writeTemp(t, "bad.md", "\xff\xfe not utf-8")
	tests := []struct {
		name string
		path string
	}{
		{name: "missing file", path: filepath.Join(t.TempDir(), "absent.md")},
		{name: "invalid utf-8", path: invalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := executeCogload(t, tt.path)
			if err == nil {
				t.Fatal("cogload error = nil, want runtime error")
			}
			if !strings.Contains(err.Error(), tt.path) {
				t.Errorf("error %q does not name %s", err, tt.path)
			}
			if got := ExitCode(err); got != exitFailure {
				t.Fatalf("ExitCode() = %d, want %d (err: %v)", got, exitFailure, err)
			}
		})
	}
}

func TestCogloadCommandRecordsSpanThroughRootHooks(t *testing.T) {
	exporter := installTestExporter(t)
	path := writeTemp(t, "doc.md", "Words here.\n")

	if err := executeRoot(t, "cogload", "--json", path); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	spans := exporter.GetSpans()
	if len(spans) != 2 {
		t.Fatalf("exported %d spans, want 2 (command span and cogload.analyze)", len(spans))
	}
	names := map[string]bool{}
	for _, span := range spans {
		names[span.Name] = true
	}
	for _, want := range []string{"cogload", "cogload.analyze"} {
		if !names[want] {
			t.Fatalf("exported span names %v, missing %q", names, want)
		}
	}
}
