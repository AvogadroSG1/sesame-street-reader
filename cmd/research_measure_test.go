package cmd

// RESEARCH HARNESS (ssr-rx6.4). Never merged. It measures Sidecar cold start
// and per-document time, and writes the cogload JSON and table output of every
// document so two hosts can be diffed. It runs only when MEASURE_OUT is set.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
)

type measureDoc struct {
	Name   string `json:"name"`
	Path   string `json:"-"` // an existing file; benchmark cases use their JSON file
	Source []byte `json:"-"`
}

type measureDocTiming struct {
	Name    string  `json:"name"`
	Bytes   int     `json:"bytes"`
	CRLF    bool    `json:"crlf"`
	Seconds float64 `json:"seconds"`
}

type measureResult struct {
	GOOS          string               `json:"goos"`
	GOARCH        string               `json:"goarch"`
	CPUs          int                  `json:"cpus"`
	Python        string               `json:"python"`
	ColdStarts    []float64            `json:"cold_start_seconds"`
	Capabilities  sidecar.Capabilities `json:"capabilities"`
	WarmFirstDoc  float64              `json:"warm_client_start_seconds"`
	Docs          []measureDocTiming   `json:"docs"`
	TotalDocsTime float64              `json:"total_docs_seconds"`
}

func TestResearchMeasureSidecar(t *testing.T) {
	out := os.Getenv("MEASURE_OUT")
	if out == "" {
		t.Skip("MEASURE_OUT is not set")
	}
	root := os.Getenv("MEASURE_ROOT")
	if root == "" {
		root = ".."
	}
	coldRuns, _ := strconv.Atoi(os.Getenv("MEASURE_COLD_RUNS"))
	// TestMain clears SESAME_SIDECAR_PYTHON and points XDG_CONFIG_HOME and
	// XDG_DATA_HOME at temp dirs. Undo that so the harness uses the CLI's real
	// default lookup: the user sidecar root and the platform config dir
	// (%AppData% on Windows). MEASURE_SIDECAR_ROOT overrides the sidecar root.
	for _, name := range []string{"XDG_CONFIG_HOME", sidecarDataDirEnv} {
		t.Setenv(name, "")
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
	sidecarRootDir := os.Getenv("MEASURE_SIDECAR_ROOT")
	if sidecarRootDir == "" {
		sidecarRootDir = userSidecarRoot()
	}
	python := installedSidecarPython(sidecarRootDir)
	if python == "" {
		t.Fatalf("no sidecar Python under %s", sidecarRootDir)
	}
	docs := measureLoadDocs(t, root, os.Getenv("MEASURE_MANIFEST"))
	for _, dir := range []string{"json", "table"} {
		if err := os.MkdirAll(filepath.Join(out, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	ctx := context.Background()
	result := measureResult{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, CPUs: runtime.NumCPU(), Python: python}
	for i := range coldRuns {
		start := time.Now()
		client, err := sidecar.Start(ctx, sidecar.Config{Python: python})
		if err != nil {
			t.Fatalf("cold start %d: %v", i, err)
		}
		result.ColdStarts = append(result.ColdStarts, time.Since(start).Seconds())
		result.Capabilities = client.Capabilities()
		if err := client.Close(); err != nil {
			t.Logf("close after cold start %d: %v", i, err)
		}
		t.Logf("cold start %d: %.2fs", i, result.ColdStarts[i])
	}

	start := time.Now()
	client, err := sidecar.Start(ctx, sidecar.Config{Python: python})
	if err != nil {
		t.Fatalf("warm client start: %v", err)
	}
	result.WarmFirstDoc = time.Since(start).Seconds()
	result.Capabilities = client.Capabilities()
	parser := prestartSidecar(ctx, func(context.Context) (syntaxSidecarClient, error) { return client, nil })
	defer parser.stop()

	for _, doc := range docs {
		vocab, err := loadVocabularyFor(filepath.Dir(doc.Path))
		if err != nil {
			t.Fatalf("%s: vocabulary: %v", doc.Name, err)
		}
		prefs, err := preferences.LoadForPath(doc.Path)
		if err != nil {
			t.Fatalf("%s: preferences: %v", doc.Name, err)
		}
		start := time.Now()
		report, err := cogload.New(cogload.WithVocabulary(vocab), cogload.WithSyntaxParser(parser)).Analyze(ctx, doc.Source)
		if err != nil {
			t.Fatalf("%s: analyze: %v", doc.Name, err)
		}
		seconds := time.Since(start).Seconds()
		result.TotalDocsTime += seconds
		result.Docs = append(result.Docs, measureDocTiming{
			Name: doc.Name, Bytes: len(doc.Source), CRLF: bytes.Contains(doc.Source, []byte("\r\n")), Seconds: seconds,
		})
		var js, table bytes.Buffer
		if err := writeCogloadJSON(&js, report, vocab.Sets(), prefs); err != nil {
			t.Fatalf("%s: json: %v", doc.Name, err)
		}
		if err := writeCogloadTableWithPreferences(&table, report, prefs, 2); err != nil {
			t.Fatalf("%s: table: %v", doc.Name, err)
		}
		file := strings.NewReplacer("/", "__", "#", "--").Replace(doc.Name)
		if err := os.WriteFile(filepath.Join(out, "json", file+".json"), js.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(out, "table", file+".txt"), table.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %.2fs", doc.Name, seconds)
	}

	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "timings.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// measureLoadDocs reads the manifest: one slash path per line, relative to
// root. A path ending in .json expands its benchmark cases: diagrammable cases
// become one document each, action-unit sentences become one document.
func measureLoadDocs(t *testing.T, root, manifest string) []measureDoc {
	t.Helper()
	f, err := os.Open(manifest)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var docs []measureDoc
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		name := strings.TrimSpace(scanner.Text())
		if name == "" || strings.HasPrefix(name, "#") {
			continue
		}
		path := filepath.Join(root, filepath.FromSlash(name))
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(name, ".json") {
			docs = append(docs, measureDoc{Name: name, Path: path, Source: data})
			continue
		}
		var bench struct {
			Cases []struct {
				ID       string `json:"id"`
				Markdown string `json:"markdown"`
				Sentence string `json:"sentence"`
			} `json:"cases"`
		}
		if err := json.Unmarshal(data, &bench); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var sentences []string
		for _, c := range bench.Cases {
			if c.Markdown != "" {
				docs = append(docs, measureDoc{Name: name + "#" + c.ID, Path: path, Source: []byte(c.Markdown)})
			}
			if c.Sentence != "" {
				sentences = append(sentences, c.Sentence)
			}
		}
		if len(sentences) > 0 {
			docs = append(docs, measureDoc{Name: name + "#sentences", Path: path, Source: []byte("# Sentences\n\n" + strings.Join(sentences, "\n\n") + "\n")})
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(docs) == 0 {
		t.Fatalf("manifest %s lists no documents", manifest)
	}
	return docs
}
