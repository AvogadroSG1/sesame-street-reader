package measure_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
)

// testdata is absolute so tests may change the working directory.
var testdata, _ = filepath.Abs("testdata")

// fixture copies testdata/project and testdata/config under a fresh root and
// returns the root with an explicit environment whose working directory is a
// different folder.
func fixture(t *testing.T) (root string, env hostenv.Env) {
	t.Helper()
	root = t.TempDir()
	copyTree(t, filepath.Join(testdata, "project"), filepath.Join(root, "project"))
	copyTree(t, filepath.Join(testdata, "config"), filepath.Join(root, "config"))
	for _, dir := range []string{"home", "data", "elsewhere"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	env = hostenv.New(filepath.Join(root, "elsewhere"), map[string]string{
		"HOME":            filepath.Join(root, "home"),
		"XDG_CONFIG_HOME": filepath.Join(root, "config"),
		"XDG_DATA_HOME":   filepath.Join(root, "data"),
	})
	return root, env
}

func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, path)
		target := filepath.Join(to, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// poisonProcess points the process at a different config, home and folder, so a
// library that still read the process would produce different output.
func poisonProcess(t *testing.T) {
	t.Helper()
	decoy := t.TempDir()
	if err := os.MkdirAll(filepath.Join(decoy, "cfg", "sesame-street-reader"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(decoy, "cfg", "sesame-street-reader", "cogload-preferences.toml"), []byte("[targets]\nmtld = 1.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(decoy, "cfg"))
	t.Setenv("HOME", decoy)
	t.Setenv("XDG_DATA_HOME", decoy)
	t.Setenv("SESAME_SIDECAR_PYTHON", "")
	t.Chdir(decoy)
}

var goldenPath = regexp.MustCompile(`\{ROOT\}[^"]*`)

func golden(t *testing.T, name, root string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testdata, name))
	if err != nil {
		t.Fatal(err)
	}
	// The goldens hold slash paths under {ROOT}. Each becomes the OS path, JSON
	// escaped, so the comparison also holds where the separator is a backslash.
	return goldenPath.ReplaceAllStringFunc(string(data), func(m string) string {
		path := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(m, "{ROOT}")))
		quoted, err := json.Marshal(path)
		if err != nil {
			t.Fatalf("quote %q: %v", path, err)
		}
		return strings.Trim(string(quoted), `"`)
	})
}

// testdata/cogload.golden.json is the output of `cogload --json` from the CLI
// as it was before the builders were extracted, so it does not come from the
// code under test.
func TestMeasureReproducesTheCLIJSONForAnExplicitEnvironment(t *testing.T) {
	poisonProcess(t)
	root, env := fixture(t)
	doc := filepath.Join(root, "project", "doc.md")
	source, err := os.ReadFile(doc)
	if err != nil {
		t.Fatal(err)
	}

	result, err := measure.Measure(context.Background(), measure.Options{Env: env}, measure.Input{Path: doc, Source: source})
	if err != nil {
		t.Fatalf("Measure: %v", err)
	}
	if result.PreferencesErr != nil {
		t.Fatalf("PreferencesErr = %v", result.PreferencesErr)
	}
	var out bytes.Buffer
	if err := measure.WriteJSON(&out, measure.BuildPayload(result.Report, result.Sets, result.Preferences)); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	if want := golden(t, "cogload.golden.json", root); out.String() != want {
		t.Fatalf("payload differs from the CLI output\n got: %s\nwant: %s", out.String(), want)
	}
}

func TestMeasureResolvesARelativePathAgainstTheEnvironmentDirectory(t *testing.T) {
	poisonProcess(t)
	root, env := fixture(t)
	project := hostenv.New(filepath.Join(root, "project"), map[string]string{
		"HOME":            filepath.Join(root, "home"),
		"XDG_CONFIG_HOME": filepath.Join(root, "config"),
		"XDG_DATA_HOME":   filepath.Join(root, "data"),
	})
	_ = env
	source, err := os.ReadFile(filepath.Join(root, "project", "doc.md"))
	if err != nil {
		t.Fatal(err)
	}

	result, err := measure.Measure(context.Background(), measure.Options{Env: project}, measure.Input{Path: "doc.md", Source: source})
	if err != nil {
		t.Fatalf("Measure: %v", err)
	}
	var out bytes.Buffer
	if err := measure.WriteJSON(&out, measure.BuildPayload(result.Report, result.Sets, result.Preferences)); err != nil {
		t.Fatal(err)
	}
	if want := golden(t, "cogload.golden.json", root); out.String() != want {
		t.Fatalf("relative path changed the payload\n got: %s\nwant: %s", out.String(), want)
	}
}

func TestMeasureReportsBadPreferencesAsAValueAndStillMeasures(t *testing.T) {
	root, env := fixture(t)
	bad := filepath.Join(root, "project", ".sesame-street-reader", "cogload-preferences.toml")
	if err := os.WriteFile(bad, []byte("[targets]\nmtld = \"x\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc := filepath.Join(root, "project", "doc.md")
	source, _ := os.ReadFile(doc)

	result, err := measure.Measure(context.Background(), measure.Options{Env: env}, measure.Input{Path: doc, Source: source})
	if err != nil {
		t.Fatalf("Measure: %v", err)
	}
	if result.PreferencesErr == nil {
		t.Fatal("PreferencesErr = nil, want the invalid file reported")
	}
	if len(result.Preferences.Files) != 0 || result.Report.Words == 0 {
		t.Fatalf("want empty preferences and a real report, got %d files and %d words", len(result.Preferences.Files), result.Report.Words)
	}
}

func TestMeasureReportsAMissingSidecarAsUnavailableMetrics(t *testing.T) {
	root, env := fixture(t)
	doc := filepath.Join(root, "project", "doc.md")
	source, _ := os.ReadFile(doc)
	result, err := measure.Measure(context.Background(), measure.Options{Env: env}, measure.Input{Path: doc, Source: source})
	if err != nil {
		t.Fatal(err)
	}
	if got := result.Report.MeanTUnitLength; got.Available || !strings.Contains(got.Reason, "the Python sidecar is not installed") {
		t.Fatalf("MeanTUnitLength = %+v, want unavailable with the install reason", got)
	}
}
