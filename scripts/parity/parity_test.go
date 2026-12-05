package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNormalizeReplacesPrefixesInEverySpelling(t *testing.T) {
	h := host{
		ConfigRoot:  `C:\Users\runner\AppData\Local\Temp\parity-config-1`,
		ProjectRoot: `D:\a\sesame-street-reader\sesame-street-reader`,
		RepoRoot:    `D:\a\sesame-street-reader\sesame-street-reader`,
	}
	roots := h.replacements()
	cases := map[string]struct{ in, want string }{
		"native table path": {
			in:   `user  C:\Users\runner\AppData\Local\Temp\parity-config-1\sesame-street-reader\cogload-preferences.toml done`,
			want: `user  <CONFIG_ROOT>/sesame-street-reader/cogload-preferences.toml done`,
		},
		"JSON-escaped backslashes": {
			in:   `"path": "D:\\a\\sesame-street-reader\\sesame-street-reader\\testdata\\parity\\cascade\\cogload-preferences.toml",`,
			want: `"path": "<PROJECT_ROOT>/testdata/parity/cascade/cogload-preferences.toml",`,
		},
		"forward-slash spelling": {
			in:   `D:/a/sesame-street-reader/sesame-street-reader/README.md`,
			want: `<PROJECT_ROOT>/README.md`,
		},
		"bare root": {
			in:   `"config": "C:\\Users\\runner\\AppData\\Local\\Temp\\parity-config-1"`,
			want: `"config": "<CONFIG_ROOT>"`,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := string(normalize([]byte(tc.in), roots)); got != tc.want {
				t.Errorf("normalize(%q)\n got %q\nwant %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestNormalizeMatchesUnixAndWindowsCaptures(t *testing.T) {
	mac := host{ConfigRoot: "/var/folders/x/T/parity-config-9", ProjectRoot: "/Users/runner/work/r/r", ConfigAlias: []string{"/private/var/folders/x/T/parity-config-9"}}
	win := host{ConfigRoot: `C:\Temp\parity-config-3`, ProjectRoot: `D:\a\r\r`}
	a := `{"files":[{"source":"user","path":"/private/var/folders/x/T/parity-config-9/sesame-street-reader/cogload-preferences.toml"},{"source":"project","path":"/Users/runner/work/r/r/testdata/parity/cascade/cogload-preferences.toml"}]}`
	b := `{"files":[{"source":"user","path":"C:\\Temp\\parity-config-3\\sesame-street-reader\\cogload-preferences.toml"},{"source":"project","path":"D:\\a\\r\\r\\testdata\\parity\\cascade\\cogload-preferences.toml"}]}`
	gotA, gotB := normalize([]byte(a), mac.replacements()), normalize([]byte(b), win.replacements())
	if !bytes.Equal(gotA, gotB) {
		t.Fatalf("normalized captures differ:\n%s\n%s", gotA, gotB)
	}
}

func TestNormalizeLeavesBuiltinPathsFloatsAndLookalikes(t *testing.T) {
	roots := host{ConfigRoot: "/tmp/cfg", ProjectRoot: "/repo"}.replacements()
	for _, in := range []string{
		`"path": "built-in/engineering.toml"`,
		`"path": "built-in\\engineering.toml"`,
		`Flesch-Kincaid Grade Level  4.215  /repository/README.md /tmp/cfg2/x`,
		`/elsewhere/repo/README.md`,
		`"mean": 16.646153846153847`,
	} {
		if got := string(normalize([]byte(in), roots)); got != in {
			t.Errorf("normalize(%q) = %q, want it unchanged", in, got)
		}
	}
}

func TestNormalizeReplacesNestedRootsLongestFirst(t *testing.T) {
	roots := host{ConfigRoot: "/repo/cfg", ProjectRoot: "/repo"}.replacements()
	got := string(normalize([]byte("/repo/cfg/a.toml /repo/b.md"), roots))
	if want := "<CONFIG_ROOT>/a.toml <PROJECT_ROOT>/b.md"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// writeCapture writes a capture directory with a host record and files.
func writeCapture(t *testing.T, h host, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	if err := writeHost(filepath.Join(dir, hostFile), h); err != nil {
		t.Fatal(err)
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestCompareEqualAfterNormalization(t *testing.T) {
	a := writeCapture(t, host{ConfigRoot: "/a/cfg", ProjectRoot: "/a/repo"}, map[string]string{
		"SETUP.md.json": `{"path": "/a/cfg/sesame-street-reader/vocabulary/org.toml"}`,
		"SETUP.md.txt":  "MTLD  93.59\n",
	})
	b := writeCapture(t, host{ConfigRoot: "/b/elsewhere/cfg", ProjectRoot: "/b/repo"}, map[string]string{
		"SETUP.md.json": `{"path": "/b/elsewhere/cfg/sesame-street-reader/vocabulary/org.toml"}`,
		"SETUP.md.txt":  "MTLD  93.59\n",
	})
	var out bytes.Buffer
	if code := run([]string{"compare", a, b}, &out, &out); code != 0 {
		t.Fatalf("exit %d, want 0:\n%s", code, out.String())
	}
	if !strings.Contains(out.String(), "0 differences") {
		t.Fatalf("stdout %q lacks 0 differences", out.String())
	}
}

func TestCompareDetectsChangedDigit(t *testing.T) {
	h := host{ConfigRoot: "/cfg", ProjectRoot: "/repo"}
	a := writeCapture(t, h, map[string]string{"SETUP.md.txt": "METRIC  VALUE\nMean Sentence Length  11.15\n"})
	b := writeCapture(t, h, map[string]string{"SETUP.md.txt": "METRIC  VALUE\nMean Sentence Length  11.16\n"})
	var out bytes.Buffer
	if code := run([]string{"compare", a, b}, &out, &out); code != 1 {
		t.Fatalf("exit %d, want 1:\n%s", code, out.String())
	}
	for _, want := range []string{"SETUP.md.txt", "line 2", "11.15", "11.16", "1 differences"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("stdout lacks %q:\n%s", want, out.String())
		}
	}
}

func TestCompareDetectsBuiltinSeparatorDrift(t *testing.T) {
	a := writeCapture(t, host{ConfigRoot: "/cfg", ProjectRoot: "/repo"}, map[string]string{
		"x.md.json": `{"path": "built-in/engineering.toml"}`,
	})
	b := writeCapture(t, host{ConfigRoot: `C:\cfg`, ProjectRoot: `D:\repo`}, map[string]string{
		"x.md.json": `{"path": "built-in\\engineering.toml"}`,
	})
	n, err := compareDirs(a, b, &bytes.Buffer{})
	if err != nil || n != 1 {
		t.Fatalf("compareDirs = %d, %v; want 1 difference", n, err)
	}
}

func TestCompareDetectsMissingFiles(t *testing.T) {
	h := host{ConfigRoot: "/cfg", ProjectRoot: "/repo"}
	a := writeCapture(t, h, map[string]string{"a.md.json": "{}", "a.md.txt": "x\n"})
	b := writeCapture(t, h, map[string]string{"a.md.json": "{}", "b.md.txt": "x\n"})
	var out bytes.Buffer
	n, err := compareDirs(a, b, &out)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("got %d differences, want 2:\n%s", n, out.String())
	}
	for _, want := range []string{"a.md.txt: missing in " + b, "b.md.txt: missing in " + a} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("stdout lacks %q:\n%s", want, out.String())
		}
	}
}

func TestCompareRefusesEmptyCaptures(t *testing.T) {
	full := writeCapture(t, host{ConfigRoot: "/cfg", ProjectRoot: "/repo"}, map[string]string{
		"SETUP.md.json": `{}`,
	})
	empty := writeCapture(t, host{ConfigRoot: "/cfg", ProjectRoot: "/repo"}, nil)
	for _, pair := range [][2]string{{empty, empty}, {full, empty}, {empty, full}} {
		var out bytes.Buffer
		if code := run([]string{"compare", pair[0], pair[1]}, &out, &out); code == 0 {
			t.Fatalf("compare %v exited 0, want failure:\n%s", pair, out.String())
		}
		if strings.Contains(out.String(), "0 differences") {
			t.Fatalf("compare %v printed 0 differences:\n%s", pair, out.String())
		}
	}
}

func TestCompareRequiresHostRecord(t *testing.T) {
	a := t.TempDir()
	b := writeCapture(t, host{ConfigRoot: "/cfg", ProjectRoot: "/repo"}, nil)
	var out bytes.Buffer
	if code := run([]string{"compare", a, b}, &out, &out); code != 2 {
		t.Fatalf("exit %d, want 2:\n%s", code, out.String())
	}
}

func TestToCRLF(t *testing.T) {
	cases := map[string]string{
		"a\nb\n":     "a\r\nb\r\n",
		"a\r\nb\n":   "a\r\nb\r\n",
		"no newline": "no newline",
		"\n\n":       "\r\n\r\n",
	}
	for in, want := range cases {
		if got := string(toCRLF([]byte(in))); got != want {
			t.Errorf("toCRLF(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCopyCRLFTreeBuildsRepoLikeCopy(t *testing.T) {
	repo := t.TempDir()
	files := map[string]string{
		"README.md":                     "# Title\n\nBody.\n",
		"docs/a.md":                     "a\n",
		"docs/cogload-preferences.toml": "[targets]\nmtld = 1.0\n",
		"docs/.sesame-street-reader/vocabulary/p.toml": "immutable = [\"x\"]\n",
		"testdata/parity/cascade/x/y.md":               "y\n",
		"unlisted.md":                                  "u\n",
	}
	for name, body := range files {
		p := filepath.Join(repo, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dst := t.TempDir()
	if err := copyCRLFTree(repo, dst, []string{"README.md", "docs/a.md"}); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Join(dst, ".git")); err != nil || !info.IsDir() {
		t.Fatalf("copy lacks a .git root marker: %v", err)
	}
	for _, name := range []string{"README.md", "docs/a.md", "docs/cogload-preferences.toml", "docs/.sesame-street-reader/vocabulary/p.toml", "testdata/parity/cascade/x/y.md"} {
		got, err := os.ReadFile(filepath.Join(dst, filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("%s not copied: %v", name, err)
		}
		if want := strings.ReplaceAll(files[name], "\n", "\r\n"); string(got) != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dst, "unlisted.md")); err == nil {
		t.Error("unlisted.md was copied")
	}
}

func TestMetricProblems(t *testing.T) {
	var full strings.Builder
	full.WriteString(`{"document":{`)
	for i, key := range metricKeys {
		if i > 0 {
			full.WriteString(",")
		}
		switch key {
		case "mean_sentence_length":
			full.WriteString(`"` + key + `": 11.5`)
		case "max_sentence_length":
			full.WriteString(`"` + key + `": {"words": 27}`)
		default:
			full.WriteString(`"` + key + `": {"status": "ok"}`)
		}
	}
	full.WriteString(`}}`)
	if got := metricProblems([]byte(full.String())); len(got) != 0 {
		t.Fatalf("complete document reported problems: %v", got)
	}

	broken := strings.Replace(full.String(), `"mtld": {"status": "ok"}`, `"mtld": {"status": "unavailable", "reason": "spaCy missing"}`, 1)
	broken = strings.Replace(broken, `"diagrammable_prose": {"status": "ok"}`, `"other": 1`, 1)
	got := metricProblems([]byte(broken))
	want := []string{`mtld: status "unavailable" (spaCy missing)`, "diagrammable_prose: missing"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := metricProblems([]byte("not json")); len(got) != 1 {
		t.Fatalf("invalid JSON reported %v", got)
	}
}

func TestParseManifest(t *testing.T) {
	docs, err := parseManifest("# comment\n\nSETUP.md # rounding\ndocs/usage.md\n")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(docs, ",") != "SETUP.md,docs/usage.md" {
		t.Fatalf("got %v", docs)
	}
	for _, bad := range []string{`docs\usage.md`, "/abs.md", "../up.md", "a//b.md", "a.md\na.md", "# only comments\n"} {
		if _, err := parseManifest(bad); err == nil {
			t.Errorf("parseManifest(%q) succeeded, want an error", bad)
		}
	}
}

func TestCheckedInManifests(t *testing.T) {
	root := filepath.Join("..", "..")
	small, err := readManifest(filepath.Join(root, filepath.FromSlash(defaultManifest)))
	if err != nil {
		t.Fatal(err)
	}
	if len(small) < 8 || len(small) > 10 {
		t.Errorf("manifest lists %d documents, want 8 to 10", len(small))
	}
	full, err := readManifest(filepath.Join(root, filepath.FromSlash(fullManifest)))
	if err != nil {
		t.Fatal(err)
	}
	for _, doc := range append(small, full...) {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(doc))); err != nil {
			t.Errorf("manifest document %s: %v", doc, err)
		}
	}
	if !strings.Contains(strings.Join(small, "\n"), "SETUP.md") || !strings.Contains(strings.Join(small, "\n"), "testdata/parity/cascade/runbooks/") {
		t.Errorf("manifest lacks SETUP.md or a level-2 cascade document: %v", small)
	}
}

func TestCaptureName(t *testing.T) {
	if got := captureName("testdata/parity/cascade/overview.md"); got != "testdata__parity__cascade__overview.md" {
		t.Fatalf("got %q", got)
	}
}

func TestTableProblems(t *testing.T) {
	ok := "Document: 10 words, 2 sentences\n\n" +
		"METRIC                      VALUE  BASIS\n" +
		"Mean Sentence Length         5.00  2 sentences\n" +
		"Entity / Layer Churn  0.62 / 0.67  line 3: the Sidecar marks metrics unavailable…\n" +
		"\n" +
		"LINE  SECTION  ENTITY CHURN\n" +
		"   1  Intro    unavailable\n"
	if got := tableProblems([]byte(ok)); len(got) != 0 {
		t.Fatalf("healthy table reported %v", got)
	}
	bad := strings.Replace(ok, "0.62 / 0.67", "unavailable", 1)
	got := tableProblems([]byte(bad))
	if len(got) != 1 || !strings.Contains(got[0], "Entity / Layer Churn") {
		t.Fatalf("got %v, want the Entity / Layer Churn row", got)
	}
	if got := tableProblems([]byte("no table\n")); len(got) != 1 {
		t.Fatalf("headerless output reported %v", got)
	}
}

func TestOnlyUnavailable(t *testing.T) {
	cases := []struct {
		problems []string
		want     bool
	}{
		{[]string{`mtld: status "unavailable" (no reply within 2m0s)`, "table: Entity / Layer Churn unavailable"}, true},
		{[]string{`mtld: status "too_short"`}, false},
		{[]string{`mtld: status "unavailable"`, "diagrammable_prose: missing"}, false},
		{[]string{"cogload: exit status 1: boom"}, false},
	}
	for _, tc := range cases {
		if got := onlyUnavailable(tc.problems); got != tc.want {
			t.Errorf("onlyUnavailable(%q) = %v, want %v", tc.problems, got, tc.want)
		}
	}
}
