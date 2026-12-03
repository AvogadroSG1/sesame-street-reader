package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func executePreferences(t *testing.T, args ...string) (string, error) {
	t.Helper()
	command := newPreferencesCommand()
	var out bytes.Buffer
	command.SetOut(&out)
	command.SetErr(&out)
	command.SetArgs(args)
	err := command.Execute()
	return out.String(), err
}

func writePreferencesFixture(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestPreferencesListCascadeAndUserOnly(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	config := filepath.Join(home, "config")
	t.Setenv("XDG_CONFIG_HOME", config)
	user := filepath.Join(config, "sesame-street-reader", "cogload-preferences.toml")
	writePreferencesFixture(t, user, "[targets]\nmean_sentence_length = 18.25\n[targets.paragraph_length]\nmean = 60\n")
	repo := filepath.Join(home, "repo")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(repo, "cogload-preferences.toml")
	writePreferencesFixture(t, project, "[targets]\nmean_sentence_length = 21.125\n[targets.paragraph_length]\nmax = 90\n")
	doc := filepath.Join(repo, "docs", "sample.md")
	writePreferencesFixture(t, doc, "sample")

	for _, path := range []string{doc, filepath.Dir(doc)} {
		out, err := executePreferences(t, "list", path, "--json")
		if err != nil {
			t.Fatalf("list %s: %v", path, err)
		}
		var payload struct {
			Files   []struct{ Source, Path string } `json:"files"`
			Targets map[string]json.RawMessage      `json:"targets"`
		}
		if err := json.Unmarshal([]byte(out), &payload); err != nil {
			t.Fatal(err)
		}
		if len(payload.Files) != 2 || payload.Files[0].Source != "user" || payload.Files[0].Path != user || payload.Files[1].Source != "project" || payload.Files[1].Path != project {
			t.Fatalf("files = %+v", payload.Files)
		}
		var sentence struct {
			Value        float64
			Source, Path string
		}
		if err := json.Unmarshal(payload.Targets["mean_sentence_length"], &sentence); err != nil {
			t.Fatal(err)
		}
		if sentence.Value != 21.125 || sentence.Source != "project" || sentence.Path != project {
			t.Fatalf("sentence target = %+v", sentence)
		}
		var paragraph map[string]struct {
			Value  float64
			Source string
		}
		if err := json.Unmarshal(payload.Targets["paragraph_length"], &paragraph); err != nil {
			t.Fatal(err)
		}
		if paragraph["mean"].Value != 60 || paragraph["mean"].Source != "user" || paragraph["max"].Value != 90 || paragraph["max"].Source != "project" {
			t.Fatalf("paragraph targets = %+v", paragraph)
		}
	}
	out, err := executePreferences(t, "list", doc)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"METRIC", "TARGET VALUE", "SOURCE", "PATH", "21.125", "60.0", "90", "user preferences", "project config", user, project} {
		if !strings.Contains(out, want) {
			t.Errorf("table missing %q: %s", want, out)
		}
	}
	out, err = executePreferences(t, "list", "--user", "--json")
	if err != nil || !strings.Contains(out, "18.25") || strings.Contains(out, project) {
		t.Fatalf("user-only list: %s, %v", out, err)
	}

	// Compact float and integer formatting in list output round-trips through set.
	compactDir := filepath.Join(home, "compact")
	if err := os.Mkdir(compactDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := executePreferences(t, "set", "--dir", compactDir, "mtld=1e-05", "mean_sentence_length=1e+21", "flesch_kincaid_grade=20.0", "max_sentence_length=20"); err != nil {
		t.Fatal(err)
	}
	listOut, err := executePreferences(t, "list", compactDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"1e-05", "1e+21", "20.0", "max_sentence_length"} {
		if !strings.Contains(listOut, want) {
			t.Errorf("compact list missing %q:\n%s", want, listOut)
		}
	}
	for _, line := range strings.Split(listOut, "\n") {
		if strings.HasPrefix(line, "max_sentence_length") {
			fields := strings.Fields(line)
			if len(fields) < 2 || fields[1] != "20" {
				t.Errorf("integer row = %q; want 20 without decimal", line)
			}
		}
		if strings.HasPrefix(line, "flesch_kincaid_grade") {
			fields := strings.Fields(line)
			if len(fields) < 2 || fields[1] != "20.0" {
				t.Errorf("float row = %q; want 20.0", line)
			}
		}
	}
}

func TestPreferencesListEmptyAndErrors(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	out, err := executePreferences(t, "list", "--user", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Files   []json.RawMessage          `json:"files"`
		Targets map[string]json.RawMessage `json:"targets"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil || payload.Files == nil || payload.Targets == nil || len(payload.Files) != 0 || len(payload.Targets) != 0 {
		t.Fatalf("empty JSON = %s, %v", out, err)
	}
	user := filepath.Join(home, "config", "sesame-street-reader", "cogload-preferences.toml")
	writePreferencesFixture(t, user, "# empty\n")
	out, err = executePreferences(t, "list", "--user")
	if err != nil || !strings.Contains(out, "No targets configured.") || !strings.Contains(out, user) {
		t.Fatalf("empty table: %s, %v", out, err)
	}
	for _, args := range [][]string{{"list", "--user", "."}, {"list", ".", "."}, {"list", "--unknown"}} {
		_, err := executePreferences(t, args...)
		if ExitCode(err) != 2 {
			t.Errorf("%v: error %v, exit %d; want 2", args, err, ExitCode(err))
		}
	}
	_, err = executePreferences(t, "list", filepath.Join(home, "missing"))
	if ExitCode(err) != 1 {
		t.Errorf("missing path: error %v, exit %d; want 1", err, ExitCode(err))
	}
	repo := filepath.Join(home, "repo")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	visible := filepath.Join(repo, "cogload-preferences.toml")
	hidden := filepath.Join(repo, ".sesame-street-reader", "cogload-preferences.toml")
	writePreferencesFixture(t, visible, "")
	writePreferencesFixture(t, hidden, "")
	_, err = executePreferences(t, "list", repo)
	if ExitCode(err) != 1 || !strings.Contains(err.Error(), visible) || !strings.Contains(err.Error(), hidden) {
		t.Errorf("collision: error %v, exit %d", err, ExitCode(err))
	}
	writePreferencesFixture(t, user, "[targets]\nunknown = 1\n")
	_, err = executePreferences(t, "list", "--user")
	if ExitCode(err) != 1 || !strings.Contains(err.Error(), user) {
		t.Errorf("invalid config: error %v, exit %d", err, ExitCode(err))
	}
}

func TestPreferencesListEmptySanitizesPaths(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	dir := filepath.Join(home, "line\nescape\x1b[31m")
	writePreferencesFixture(t, filepath.Join(dir, "cogload-preferences.toml"), "# empty\n")
	out, err := executePreferences(t, "list", dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "\x1b") || strings.Contains(out, "line\nescape") ||
		!strings.Contains(out, "line?escape?[31m") {
		t.Fatalf("empty list contains unsanitized path: %q", out)
	}
}

type errWriter struct{ err error }

func (w errWriter) Write([]byte) (int, error) { return 0, w.err }

func assertSpanOutcome(t *testing.T, span tracetest.SpanStub, wantErr bool) {
	t.Helper()
	if !wantErr {
		if span.Status.Code != codes.Unset {
			t.Errorf("success span %s status = (%v, %q); want Unset", span.Name, span.Status.Code, span.Status.Description)
		}
		for _, ev := range span.Events {
			if ev.Name == "exception" {
				t.Errorf("success span %s has unexpected exception event: %+v", span.Name, ev)
			}
		}
		return
	}
	if span.Status.Code != codes.Error || span.Status.Description == "" {
		t.Errorf("failed span %s status = (%v, %q); want Error with description", span.Name, span.Status.Code, span.Status.Description)
	}
	hasException := false
	for _, ev := range span.Events {
		if ev.Name != "exception" {
			continue
		}
		for _, attr := range ev.Attributes {
			if attr.Key == attribute.Key("exception.message") && attr.Value.AsString() != "" {
				hasException = true
			}
		}
	}
	if !hasException {
		t.Errorf("failed span %s missing exception.message event: %+v", span.Name, span.Events)
	}
}

func TestPreferencesListExportsSpanOnSuccessAndFailure(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	exporter := installTestExporter(t)

	// Verify root hooks wire preferences.list telemetry on success and runtime error.
	if err := executeRoot(t, "preferences", "list", home); err != nil {
		t.Fatal(err)
	}
	if err := executeRoot(t, "preferences", "list", filepath.Join(home, "missing")); ExitCode(err) != 1 {
		t.Fatalf("missing path error = %v", err)
	}

	// Use fresh command instances so flags never leak between argument/writer failure cases.
	shutdown, err := setupTelemetry(context.Background(), telemetryOptions{
		SpanExporter: exporter,
		MetricReader: sdkmetric.NewManualReader(),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := shutdown(context.Background()); err != nil {
			t.Errorf("telemetry shutdown: %v", err)
		}
	})
	if _, err := executePreferences(t, "list", "--user", home); ExitCode(err) != 2 {
		t.Fatalf("user+path error = %v", err)
	}
	if _, err := executePreferences(t, "list", home, home); ExitCode(err) != 2 {
		t.Fatalf("too many args error = %v", err)
	}
	// Failing writer path on list.
	cmd := newPreferencesCommand()
	cmd.SetOut(errWriter{errors.New("write failed")})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"list", home})
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected writer failure on preferences list")
	}

	var listSpans []tracetest.SpanStub
	for _, span := range exporter.GetSpans() {
		if span.Name == "preferences.list" {
			listSpans = append(listSpans, span)
		}
	}
	if len(listSpans) != 5 {
		t.Fatalf("exported %d preferences.list spans, want 5", len(listSpans))
	}
	assertSpanOutcome(t, listSpans[0], false)
	for i := 1; i < len(listSpans); i++ {
		assertSpanOutcome(t, listSpans[i], true)
	}
}

func TestPreferencesAuthoringCLI(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	dir := filepath.Join(home, "project")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args   []string
		code   int
		output string
	}{
		{[]string{"init"}, 0, "wrote "},
		{[]string{"init"}, 0, "kept "},
		{[]string{"set", "mtld=70", "paragraph_length.max=80"}, 0, "updated "},
		{[]string{"unset", "paragraph_length"}, 0, "updated "},
		{[]string{"unset", "paragraph_length"}, 0, "unchanged "},
		{[]string{"unset", "--all"}, 0, "updated "},
		{[]string{"init", "--dir", dir, "--visible"}, 0, "wrote "},
		{[]string{"set", "--dir", dir, "mtld=2"}, 0, "updated "},
		{[]string{"init", "--dir", dir}, 0, "kept "},
		{[]string{"init", "extra"}, 2, ""},
		{[]string{"set"}, 2, ""},
		{[]string{"unset"}, 2, ""},
		{[]string{"unset", "--all", "mtld"}, 2, ""},
		{[]string{"set", "mtld=1", "max_sentence_length=28.0"}, 2, ""},
		{[]string{"set", "--json", "mtld=1"}, 2, ""},
		{[]string{"unset", "--visible", "mtld"}, 2, ""},
		{[]string{"init", "--dir", ""}, 2, ""},
		{[]string{"set", "--dir", "", "mtld=1"}, 2, ""},
		{[]string{"unset", "--dir", "", "mtld"}, 2, ""},
		{[]string{"init", "--user", "--dir", dir}, 2, ""},
		{[]string{"init", "--visible"}, 2, ""},
		{[]string{"init", "--dir", home}, 2, ""},
		{[]string{"init", "--dir", filepath.Join(home, "missing")}, 1, ""},
	} {
		out, err := executePreferences(t, tc.args...)
		if ExitCode(err) != tc.code || !strings.Contains(out, tc.output) {
			t.Errorf("%v: output %q error %v (code %d), want %d and %q", tc.args, out, err, ExitCode(err), tc.code, tc.output)
		}
	}
}

func TestPreferencesAuthoringSpans(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	exporter := tracetest.NewInMemoryExporter()
	shutdown, err := setupTelemetry(context.Background(), telemetryOptions{
		SpanExporter: exporter,
		MetricReader: sdkmetric.NewManualReader(),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := shutdown(context.Background()); err != nil {
			t.Errorf("telemetry shutdown: %v", err)
		}
	})
	missing := filepath.Join(home, "missing")
	cases := []struct {
		name    string
		args    []string
		wantErr bool
		failOut bool
	}{
		{"preferences.init", []string{"init"}, false, false},
		{"preferences.init", []string{"init", "extra"}, true, false},
		{"preferences.init", []string{"init", "--dir", missing}, true, false},
		{"preferences.init", []string{"init"}, true, true},
		{"preferences.set", []string{"set", "mtld=1"}, false, false},
		{"preferences.set", []string{"set", "bad"}, true, false},
		{"preferences.set", []string{"set", "--dir", missing, "mtld=1"}, true, false},
		{"preferences.set", []string{"set", "mtld=2"}, true, true},
		{"preferences.unset", []string{"unset", "mtld"}, false, false},
		{"preferences.unset", []string{"unset", "bad"}, true, false},
		{"preferences.unset", []string{"unset", "--dir", missing, "mtld"}, true, false},
		{"preferences.unset", []string{"unset", "mtld"}, true, true},
	}
	for _, tc := range cases {
		exporter.Reset()
		cmd := newPreferencesCommand()
		if tc.failOut {
			cmd.SetOut(errWriter{errors.New("stdout broken")})
			cmd.SetErr(errWriter{errors.New("stderr broken")})
		} else {
			cmd.SetOut(&bytes.Buffer{})
			cmd.SetErr(&bytes.Buffer{})
		}
		cmd.SetArgs(tc.args)
		err := cmd.Execute()
		if (err != nil) != tc.wantErr {
			t.Fatalf("%v: err = %v, wantErr = %v", tc.args, err, tc.wantErr)
		}
		var matched []tracetest.SpanStub
		for _, span := range exporter.GetSpans() {
			if span.Name == tc.name {
				matched = append(matched, span)
			}
		}
		if len(matched) != 1 {
			t.Fatalf("%v: exported %d %s spans, want 1", tc.args, len(matched), tc.name)
		}
		assertSpanOutcome(t, matched[0], tc.wantErr)
	}
}

func TestPreferencesAuthoringSanitizesStatusPaths(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	dir := filepath.Join(home, "bad\npath\x1b[31m")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"init", "--dir", dir}, {"init", "--dir", dir},
		{"set", "--dir", dir, "mtld=1"},
		{"unset", "--dir", dir, "mtld"},
		{"unset", "--dir", dir, "mtld"},
	} {
		out, err := executePreferences(t, args...)
		if err != nil || strings.Contains(out, "\x1b") || strings.Contains(out, "bad\npath") || !strings.Contains(out, "bad?path?[31m") {
			t.Errorf("%v: output %q error %v", args, out, err)
		}
	}
}

func TestPreferencesUnknownSubcommandExitsUsage(t *testing.T) {
	out, err := executePreferences(t)
	if err != nil || !strings.Contains(out, "Manage cognitive load metric preferences") {
		t.Fatalf("bare preferences = %q, %v; want help and exit 0", out, err)
	}
	_, err = executePreferences(t, "frobnicate")
	if ExitCode(err) != exitUsage || err == nil || !strings.Contains(err.Error(), "frobnicate") {
		t.Fatalf("preferences frobnicate error = %v (exit %d); want usage exit 2 naming frobnicate", err, ExitCode(err))
	}
}
