package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/tidwall/gjson"
)

// metricKeys are the thirteen Cognitive Load Metrics in `cogload --json`
// document order (docs/cognitive-load-metrics-reference.md).
var metricKeys = []string{
	"mean_sentence_length",
	"flesch_kincaid_grade",
	"max_sentence_length",
	"paragraph_length",
	"mtld",
	"nominalization_density",
	"mean_t_unit_length",
	"clauses_per_t_unit",
	"requirement_action_density",
	"list_as_prose",
	"entity_layer_churn",
	"prose_comparison",
	"diagrammable_prose",
}

// host records where a capture ran, so compare can normalize exactly these
// prefixes and nothing else.
type host struct {
	OS          string   `json:"os"`
	Arch        string   `json:"arch"`
	CRLF        bool     `json:"crlf"`
	ConfigRoot  string   `json:"config_root"`
	ProjectRoot string   `json:"project_root"`
	RepoRoot    string   `json:"repo_root"`
	Aliases     []string `json:"aliases,omitempty"`
	ConfigAlias []string `json:"config_aliases,omitempty"`
}

type captureOptions struct {
	binary     string
	out        string
	configRoot string
	crlf       bool
	manifest   manifestFlags
}

func runCapture(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("capture", flag.ContinueOnError)
	var o captureOptions
	fs.StringVar(&o.binary, "binary", "", "sesame-street-reader binary to run (required)")
	fs.StringVar(&o.out, "out", "", "directory to write captures to (required)")
	fs.StringVar(&o.configRoot, "config-root", "", "user config root to install the fixture into (default: a temp dir)")
	fs.BoolVar(&o.crlf, "crlf", false, "measure CRLF copies of every document")
	o.manifest.register(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("capture takes no positional arguments: %v", fs.Args())
	}
	if o.binary == "" || o.out == "" {
		return fmt.Errorf("capture requires --binary and --out")
	}
	return capture(o, stdout)
}

func capture(o captureOptions, stdout io.Writer) error {
	repoRoot, err := os.Getwd()
	if err != nil {
		return err
	}
	binary, err := filepath.Abs(o.binary)
	if err != nil {
		return err
	}
	out, err := filepath.Abs(o.out)
	if err != nil {
		return err
	}
	manifest, err := o.manifest.path(repoRoot)
	if err != nil {
		return err
	}
	docs, err := readManifest(manifest)
	if err != nil {
		return err
	}
	configRoot, err := prepareConfigRoot(repoRoot, o.configRoot)
	if err != nil {
		return err
	}
	projectRoot := repoRoot
	if o.crlf {
		projectRoot, err = os.MkdirTemp("", "parity-crlf-")
		if err != nil {
			return err
		}
		defer func() { _ = os.RemoveAll(projectRoot) }()
		if err := copyCRLFTree(repoRoot, projectRoot, docs); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	h := host{
		OS: runtime.GOOS, Arch: runtime.GOARCH, CRLF: o.crlf,
		ConfigRoot: configRoot, ProjectRoot: projectRoot, RepoRoot: repoRoot,
		Aliases:     aliases(projectRoot, repoRoot),
		ConfigAlias: aliases(configRoot),
	}
	if err := writeHost(filepath.Join(out, hostFile), h); err != nil {
		return err
	}
	env := captureEnv(os.Environ(), configRoot)
	failed := 0
	for _, doc := range docs {
		problems, err := captureWithRetry(binary, projectRoot, doc, out, env, os.Stderr)
		if err != nil {
			return err
		}
		if len(problems) > 0 {
			failed++
			_, _ = fmt.Fprintf(stdout, "FAIL %s %s\n", doc, strings.Join(problems, "; "))
			continue
		}
		_, _ = fmt.Fprintf(stdout, "ok %s %d/%d metrics ok\n", doc, len(metricKeys), len(metricKeys))
	}
	if failed > 0 {
		_, _ = fmt.Fprintf(stdout, "%d of %d documents failed\n", failed, len(docs))
		return errFailed
	}
	return nil
}

// sidecarAttempts bounds how often a document is re-captured when its only
// problems are metrics the Sidecar marked unavailable (a model load or parser
// time budget exceeded on a busy runner). A retry re-runs both reports, so the
// recorded outputs always come from one attempt, and a document that never
// passes still fails.
const sidecarAttempts = 3

func captureWithRetry(binary, projectRoot, doc, out string, env []string, log io.Writer) ([]string, error) {
	for attempt := 1; ; attempt++ {
		problems, err := captureDoc(binary, projectRoot, doc, out, env)
		if err != nil || len(problems) == 0 || attempt == sidecarAttempts || !onlyUnavailable(problems) {
			return problems, err
		}
		_, _ = fmt.Fprintf(log, "retry %s (attempt %d of %d): %s\n", doc, attempt+1, sidecarAttempts, strings.Join(problems, "; "))
	}
}

// onlyUnavailable reports whether every problem is a metric the Sidecar marked
// unavailable, as opposed to a missing metric, a too_short status or a crash.
func onlyUnavailable(problems []string) bool {
	for _, p := range problems {
		table := strings.HasPrefix(p, "table: ") && strings.Contains(p, "unavailable")
		if !table && !strings.Contains(p, `status "unavailable"`) {
			return false
		}
	}
	return true
}

// prepareConfigRoot creates the user config root and installs the checked-in
// User Preferences and user Vocabulary Set fixture into it.
func prepareConfigRoot(repoRoot, configRoot string) (string, error) {
	var err error
	if configRoot == "" {
		configRoot, err = os.MkdirTemp("", "parity-config-")
	} else {
		configRoot, err = filepath.Abs(configRoot)
		if err == nil {
			err = os.MkdirAll(configRoot, 0o755)
		}
	}
	if err != nil {
		return "", err
	}
	src := filepath.Join(repoRoot, filepath.FromSlash(userConfigDir))
	err = filepath.WalkDir(src, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		dst := filepath.Join(configRoot, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	})
	if err != nil {
		return "", fmt.Errorf("install user config fixture: %w", err)
	}
	return configRoot, nil
}

// captureEnv passes the host environment through, with the user config
// directory pointed at the fixture root.
func captureEnv(base []string, configRoot string) []string {
	override := map[string]string{"XDG_CONFIG_HOME": configRoot}
	if runtime.GOOS == "windows" {
		override["APPDATA"] = configRoot
	}
	env := make([]string, 0, len(base)+len(override))
	for _, kv := range base {
		key, _, _ := strings.Cut(kv, "=")
		if _, ok := override[envKey(key)]; ok {
			continue
		}
		env = append(env, kv)
	}
	for key, value := range override {
		env = append(env, key+"="+value)
	}
	return env
}

// envKey folds case on Windows, where environment names are case-insensitive.
func envKey(key string) string {
	if runtime.GOOS == "windows" {
		return strings.ToUpper(key)
	}
	return key
}

// aliases returns symlink-resolved spellings of roots that differ from the
// roots themselves (macOS /var -> /private/var, for example).
func aliases(roots ...string) []string {
	var out []string
	for _, root := range roots {
		resolved, err := filepath.EvalSymlinks(root)
		if err == nil && resolved != root {
			out = append(out, resolved)
		}
	}
	return out
}

func writeHost(file string, h host) error {
	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(file, append(data, '\n'), 0o644)
}

// captureDoc runs the JSON and table reports for one document, writes both,
// and returns the reasons the document is not 13/13 ok.
func captureDoc(binary, projectRoot, doc, out string, env []string) ([]string, error) {
	path := filepath.Join(projectRoot, filepath.FromSlash(doc))
	name := captureName(doc)
	var problems []string
	jsonOut, jsonErr := runCogload(binary, projectRoot, env, "cogload", "--json", path)
	if err := os.WriteFile(filepath.Join(out, name+".json"), jsonOut, 0o644); err != nil {
		return nil, err
	}
	if jsonErr != "" {
		problems = append(problems, "cogload --json: "+jsonErr)
	} else {
		problems = append(problems, metricProblems(jsonOut)...)
	}
	tableOut, tableErr := runCogload(binary, projectRoot, env, "cogload", path)
	if err := os.WriteFile(filepath.Join(out, name+".txt"), tableOut, 0o644); err != nil {
		return nil, err
	}
	if tableErr != "" {
		problems = append(problems, "cogload: "+tableErr)
	} else {
		problems = append(problems, tableProblems(tableOut)...)
	}
	return problems, nil
}

// tableProblems lists the document-level metric rows of a human table that
// read "unavailable". The table run is a separate process from the JSON run,
// so a Sidecar failure in only one of them must still fail the document.
func tableProblems(data []byte) []string {
	var problems []string
	valueEnd := -1 // the VALUE column is right-aligned and ends here
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		switch {
		case valueEnd < 0 && strings.HasPrefix(line, "METRIC "):
			if i := strings.Index(line, "VALUE"); i >= 0 {
				valueEnd = i + len("VALUE")
			}
		case valueEnd < 0:
		case strings.TrimSpace(line) == "":
			return problems
		case len(line) >= valueEnd && strings.Contains(line[:valueEnd], "unavailable"):
			problems = append(problems, "table: "+strings.TrimSpace(line[:valueEnd]))
		}
	}
	if valueEnd < 0 {
		problems = append(problems, "table: no METRIC header")
	}
	return problems
}

// runCogload returns the command's stdout, and a one-line failure reason when
// it did not exit 0.
func runCogload(binary, dir string, env []string, args ...string) ([]byte, string) {
	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	cmd.Env = env
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		reason := strings.Join(strings.Fields(errOut.String()), " ")
		if len(reason) > 300 {
			reason = reason[:300] + "…"
		}
		return out.Bytes(), fmt.Sprintf("%v: %s", err, reason)
	}
	return out.Bytes(), ""
}

// metricProblems lists every metric that is missing from the JSON document or
// carries a status other than "ok". A metric without a status field is ok
// when present.
func metricProblems(data []byte) []string {
	if !gjson.ValidBytes(data) {
		return []string{"cogload --json printed invalid JSON"}
	}
	document := gjson.GetBytes(data, "document")
	if !document.IsObject() {
		return []string{"cogload --json has no document object"}
	}
	var problems []string
	for _, key := range metricKeys {
		metric := document.Get(key)
		if !metric.Exists() {
			problems = append(problems, key+": missing")
			continue
		}
		status := metric.Get("status")
		if !status.Exists() || status.String() == "ok" {
			continue
		}
		problem := fmt.Sprintf("%s: status %q", key, status.String())
		if reason := metric.Get("reason").String(); reason != "" {
			problem += " (" + reason + ")"
		}
		problems = append(problems, problem)
	}
	return problems
}
