package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// requiredTools are the nine tools every install channel must discover.
var requiredTools = []string{
	"await_tuning_action", "list_target_values", "list_vocabulary_sets", "measure_document",
	"measure_sections", "publish_tuning_try", "read_workflow", "start_tuning_session", "update_target_values",
}

// workflowEntry is the key read_workflow returns when the caller omits file.
const workflowEntry = "cognitive-load-writer/SKILL.md"

// metricKeys are the thirteen Cognitive Load Metrics, in the order of
// scripts/parity/capture.go. Each must be present in the measured Document. One
// that carries a status must report "ok".
var metricKeys = []string{
	"mean_sentence_length", "flesch_kincaid_grade", "max_sentence_length",
	"paragraph_length", "mtld", "nominalization_density", "mean_t_unit_length",
	"clauses_per_t_unit", "requirement_action_density", "list_as_prose",
	"entity_layer_churn", "prose_comparison", "diagrammable_prose",
}

// sampleText is measured inline, so the probe needs no Folder Grant. MTLD needs
// at least 100 eligible Words (internal/cogload), so the prose is longer than a
// smoke check would otherwise need. A test measures it with the real code.
const sampleText = "# Smoke check\n\n" +
	"The release must pass every check before it ships. The team reads each report, compares the results with the last release, " +
	"and files a ticket when a number moves. A reader who opens the document should find short sentences, plain words, " +
	"and a clear order of steps.\n\n" +
	"The checks cover the install, the version, the tool list, and one real measurement. Each check names the channel that failed, " +
	"so a person can repair the right path quickly. When every check passes, the release goes out to all users " +
	"on every supported system.\n\n" +
	"A failed check never hides behind a green mark. The report lists the channel, the step, and the reason in one short line. " +
	"Maintainers then decide whether to fix the package, rebuild the bundle, or publish a new version tomorrow morning.\n\n" +
	"- First item.\n- Second item.\n"

// ProbeOptions say how to launch one installed or unpacked executable and what
// to require of it.
type ProbeOptions struct {
	// Channel names the install path in every result: homebrew, scoop,
	// install-script or a bundle.
	Channel string
	Exe     string
	// Args default to ["mcp"].
	Args []string
	// Env defaults to the current environment.
	Env []string
	Dir string
	// WantVersion is the release version X.Y.Z. Empty skips the check.
	WantVersion string
	// RequireMetrics demands all thirteen metrics ok and both models available.
	RequireMetrics bool
	// WaitReady keeps measuring while setup reports "installing", up to this long.
	WaitReady time.Duration
	// CallTimeout bounds each request. Model start-up is the longest wait.
	CallTimeout time.Duration
}

// SetupReport is the setup block of the last measurement.
type SetupReport struct {
	Stage         string
	RepairCommand string
	Spacy, Gliner bool
}

// Outcome is the evidence one probe collected.
type Outcome struct {
	Channel      string
	Version      string
	Tools        []string
	WorkflowFile string
	Measured     bool
	MetricsOK    int
	Setup        SetupReport
	Problems     []string
	// gaps say why each metric was not ok in the last measurement.
	gaps []string
}

// OK reports whether every check passed.
func (o Outcome) OK() bool { return len(o.Problems) == 0 }

// String is the one result line: PASS with the evidence, or FAIL naming the
// channel and every problem.
func (o Outcome) String() string {
	if !o.OK() {
		return fmt.Sprintf("FAIL channel=%s: %s", o.Channel, strings.Join(o.Problems, "; "))
	}
	return fmt.Sprintf("PASS channel=%s version=%s tools=%d workflow=%s measurement=ok metrics=%d/%d",
		o.Channel, o.Version, len(o.Tools), o.WorkflowFile, o.MetricsOK, len(metricKeys))
}

func (o *Outcome) fail(format string, args ...any) {
	o.Problems = append(o.Problems, fmt.Sprintf(format, args...))
}

// Probe launches the executable and does what a host does: it checks the
// version, discovers the tools, reads the workflow and measures a Document over
// stdio. It never returns an error: every failure becomes a Problem.
func Probe(ctx context.Context, opts ProbeOptions) Outcome {
	out := Outcome{Channel: opts.Channel}
	env := opts.Env
	if env == nil {
		env = os.Environ()
	}
	args := opts.Args
	if args == nil {
		args = []string{"mcp"}
	}
	timeout := opts.CallTimeout
	if timeout == 0 {
		timeout = 10 * time.Minute
	}

	if opts.WantVersion != "" {
		out.Version = opts.WantVersion
		if err := checkVersion(ctx, opts.Exe, env, opts.Dir, opts.WantVersion); err != nil {
			out.fail("%v", err)
		}
	}
	sess, err := startSession(ctx, opts.Exe, args, env, opts.Dir)
	if err != nil {
		out.fail("%v", err)
		return out
	}
	callCtx := func() (context.Context, context.CancelFunc) { return context.WithTimeout(ctx, timeout) }

	probeSession(sess, &out, opts, callCtx)

	if err := sess.close(); err != nil {
		out.fail("closing the session: %v", err)
	}
	if len(sess.noise) > 0 {
		out.fail("stdout held a line that is not JSON-RPC: %q", truncate(sess.noise[0], 120))
	}
	return out
}

func probeSession(sess *session, out *Outcome, opts ProbeOptions, callCtx func() (context.Context, context.CancelFunc)) {
	ctx, cancel := callCtx()
	defer cancel()
	if _, err := sess.call(ctx, "initialize", map[string]any{
		"protocolVersion": protocolVersion, "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "mcpsmoke", "version": "1"},
	}); err != nil {
		out.fail("%v", err)
		return
	}
	if err := sess.send(map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}); err != nil {
		out.fail("notifications/initialized: %v", err)
		return
	}

	// Tool discovery.
	ctx, cancel = callCtx()
	defer cancel()
	raw, err := sess.call(ctx, "tools/list", map[string]any{})
	if err != nil {
		out.fail("%v", err)
		return
	}
	var listed struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(raw, &listed); err != nil {
		out.fail("tools/list: %v", err)
		return
	}
	for _, tool := range listed.Tools {
		out.Tools = append(out.Tools, tool.Name)
	}
	sort.Strings(out.Tools)
	for _, name := range requiredTools {
		if !contains(out.Tools, name) {
			out.fail("tools/list lacks %s (found %s)", name, strings.Join(out.Tools, ", "))
		}
	}

	// The workflow read.
	ctx, cancel = callCtx()
	defer cancel()
	workflow, err := callTool(ctx, sess, "read_workflow", map[string]any{})
	switch {
	case err != nil:
		out.fail("%v", err)
	default:
		var body struct {
			File    string `json:"file"`
			Content string `json:"content"`
		}
		if err := json.Unmarshal(workflow, &body); err != nil || body.File != workflowEntry || strings.TrimSpace(body.Content) == "" {
			out.fail("read_workflow returned file %q, want %s with content", body.File, workflowEntry)
		} else {
			out.WorkflowFile = body.File
		}
	}

	// The measurement, repeated while a setup the caller started still runs.
	deadline := time.Now().Add(opts.WaitReady)
	for {
		ctx, cancel = callCtx()
		doc, err := callTool(ctx, sess, "measure_document", map[string]any{"text": sampleText})
		cancel()
		if err != nil {
			out.fail("%v", err)
			return
		}
		out.Setup, out.MetricsOK = readMeasurement(doc, out)
		if out.Setup.Stage == "installing" && time.Now().Before(deadline) {
			time.Sleep(pollInterval)
			continue
		}
		break
	}
	out.Measured = true
	if opts.RequireMetrics {
		requireAllMetrics(out)
	}
}

// pollInterval is how long a probe waits between measurements while setup runs.
var pollInterval = 10 * time.Second

func checkVersion(ctx context.Context, exe string, env []string, dir, version string) error {
	cmd := exec.CommandContext(ctx, exe, "--version") //nolint:gosec // the executable under test
	cmd.Env, cmd.Dir = env, dir
	raw, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("%s --version: %w", exe, err)
	}
	want := "sesame-street-reader version " + version
	if got := strings.TrimSpace(string(raw)); got != want {
		return fmt.Errorf("--version printed %q, want %q", got, want)
	}
	return nil
}

// callTool calls one tool and returns its structured content. A tool error is
// an error naming the tool.
func callTool(ctx context.Context, sess *session, name string, arguments map[string]any) (json.RawMessage, error) {
	raw, err := sess.call(ctx, "tools/call", map[string]any{"name": name, "arguments": arguments})
	if err != nil {
		return nil, err
	}
	var result struct {
		IsError           bool            `json:"isError"`
		StructuredContent json.RawMessage `json:"structuredContent"`
		Content           []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if result.IsError {
		text := ""
		if len(result.Content) > 0 {
			text = truncate(result.Content[0].Text, 200)
		}
		return nil, fmt.Errorf("%s returned a tool error: %s", name, text)
	}
	if len(result.StructuredContent) == 0 {
		return nil, fmt.Errorf("%s returned no structured content", name)
	}
	return result.StructuredContent, nil
}

// measurement is the part of a measure_document result the probe reads.
type measurement struct {
	Setup struct {
		Stage         string `json:"stage"`
		RepairCommand string `json:"repair_command"`
		Models        struct {
			Spacy  struct{ Available bool } `json:"spacy"`
			Gliner struct{ Available bool } `json:"gliner"`
		} `json:"models"`
	} `json:"setup"`
	Document map[string]json.RawMessage `json:"document"`
}

// readMeasurement records the setup block and counts the metrics that are ok.
// The reasons for the others are kept for requireAllMetrics.
func readMeasurement(raw json.RawMessage, out *Outcome) (SetupReport, int) {
	var m measurement
	if err := json.Unmarshal(raw, &m); err != nil || m.Document == nil {
		out.fail("measure_document returned no document object")
		return SetupReport{}, 0
	}
	report := SetupReport{
		Stage: m.Setup.Stage, RepairCommand: m.Setup.RepairCommand,
		Spacy: m.Setup.Models.Spacy.Available, Gliner: m.Setup.Models.Gliner.Available,
	}
	ok, problems := countMetrics(m.Document)
	out.gaps = problems
	return report, ok
}

// countMetrics counts the metrics that are present and ok, and says why the
// rest are not. A metric is a JSON number, or an object that is not empty. An
// object that carries a status counts only when the status is the string "ok".
// Null, malformed, empty and other values never count.
func countMetrics(doc map[string]json.RawMessage) (int, []string) {
	var problems []string
	ok := 0
	for _, key := range metricKeys {
		value, found := doc[key]
		if !found {
			problems = append(problems, key+": missing")
			continue
		}
		if why := metricProblem(value); why != "" {
			problems = append(problems, key+": "+why)
			continue
		}
		ok++
	}
	return ok, problems
}

// metricProblem says why a metric value is not ok, or returns "" when it is.
func metricProblem(value json.RawMessage) string {
	var decoded any
	if err := json.Unmarshal(value, &decoded); err != nil {
		return "malformed value"
	}
	switch v := decoded.(type) {
	case nil:
		return "null value"
	case float64:
		return ""
	case map[string]any:
		if len(v) == 0 {
			return "empty object"
		}
		raw, hasStatus := v["status"]
		if !hasStatus {
			return ""
		}
		status, isString := raw.(string)
		if !isString || status == "" {
			return fmt.Sprintf("status %v is not a non-empty string", raw)
		}
		if status != "ok" {
			reason, _ := v["reason"].(string)
			return strings.TrimSpace(fmt.Sprintf("status %q %s", status, reason))
		}
		return ""
	}
	return "not a number or object"
}

func requireAllMetrics(out *Outcome) {
	if out.MetricsOK != len(metricKeys) {
		out.fail("not %d/%d metrics ok (%d): %s", len(metricKeys), len(metricKeys), out.MetricsOK, strings.TrimSpace(strings.Join(out.gaps, "; ")))
	}
	if !out.Setup.Spacy {
		out.fail("setup reports spacy unavailable (stage %q)", out.Setup.Stage)
	}
	if !out.Setup.Gliner {
		out.fail("setup reports gliner unavailable (stage %q)", out.Setup.Stage)
	}
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
