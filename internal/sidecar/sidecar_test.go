package sidecar

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

// fakeModeEnv selects how the fake interpreter behaves. The test binary runs as
// the interpreter: TestMain takes over before any test runs, so no Python is needed.
const fakeModeEnv = "SIDECAR_TEST_FAKE_MODE"

func TestMain(m *testing.M) {
	if mode := os.Getenv(fakeModeEnv); mode != "" {
		runFake(mode)
		os.Exit(0)
	}
	// Keep the sidecar script cache out of the user's real cache directory.
	cacheDir, err := os.MkdirTemp("", "ssr-sidecar-cache")
	if err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
	_ = os.Setenv("XDG_CACHE_HOME", cacheDir)
	code := m.Run()
	_ = os.RemoveAll(cacheDir)
	os.Exit(code)
}

// runFake plays the sidecar protocol in one of several broken or working ways.
func runFake(mode string) {
	stdin := bufio.NewReader(os.Stdin)
	ready := func() {
		line := `{"ready": true, "model": "fake"}`
		if mode == "capabilities" {
			line = `{"ready": true, "model": "fake", "capabilities": {"spacy": {"available": true, "model": "spacy-fake", "revision": "spacy-rev"}, "gliner": {"available": false, "model": "gliner-fake", "revision": "gliner-rev", "reason": "no GLiNER"}}}`
		}
		_, _ = os.Stdout.WriteString(line + "\n")
	}

	switch mode {
	case "sleep-before-ready":
		time.Sleep(10 * time.Second)
	case "silent":
		// Never sends the ready line. It waits for stdin to close, as the real sidecar does.
		_, _ = io.Copy(io.Discard, stdin)
	case "not-ready":
		_, _ = os.Stdout.WriteString(`{"ready": false, "error": "no model"}` + "\n")
		os.Exit(1)
	case "exit-after-ready":
		ready()
		os.Exit(0)
	case "exit-early":
		_, _ = os.Stderr.WriteString("boom at start\n")
		os.Exit(3)
	case "noisy":
		// Writes far more to stderr than a pipe holds before and during requests.
		big := strings.Repeat("diagnostic line\n", 1<<16)
		_, _ = os.Stderr.WriteString(big)
		ready()
		for serveFake(stdin) {
			_, _ = os.Stderr.WriteString(big)
		}
	case "ok", "capabilities", "check-empty-spans", "check-code-spans":
		ready()
		for serveFakeWithSpanCheck(stdin, mode == "check-empty-spans", mode == "check-code-spans") {
		}
	case "check-ids":
		ready()
		for want := 1; ; want++ {
			req, ok := readRequestData(stdin)
			if !ok {
				return
			}
			if req.ID != want {
				os.Exit(12)
			}
			_, _ = os.Stdout.WriteString(`{"id": ` + itoa(req.ID) + `, "results": [{"fragment": true, "t_units": []}]}` + "\n")
		}
	case "exit-on-request":
		ready()
		readRequest(stdin)
		_, _ = os.Stderr.WriteString("fatal: bad state\n")
		os.Exit(2)
	case "garbage":
		ready()
		readRequest(stdin)
		_, _ = os.Stdout.WriteString("this is not json\n")
		_, _ = io.Copy(io.Discard, stdin)
	case "wrong-count":
		ready()
		id, _ := readRequest(stdin)
		_, _ = os.Stdout.WriteString(`{"id": ` + itoa(id) + `, "results": []}` + "\n")
		_, _ = io.Copy(io.Discard, stdin)
	case "error-reply":
		ready()
		readRequest(stdin)
		_, _ = os.Stdout.WriteString(`{"id": null, "error": "malformed request: nope"}` + "\n")
		_, _ = io.Copy(io.Discard, stdin)
	case "report-script":
		// Reports the program it was asked to run as its model.
		script := ""
		if len(os.Args) > 1 {
			script = os.Args[1]
		}
		model, _ := json.Marshal(script)
		_, _ = os.Stdout.WriteString(`{"ready": true, "model": ` + string(model) + "}\n")
		_, _ = io.Copy(io.Discard, stdin)
	case "tree":
		// Reports its PID as its model. Only on the first request, which comes
		// after Start has set up the process, does it start a grandchild, whose
		// PID it reports as the action units. Then it ignores stdin, so only a
		// kill stops it.
		_, _ = os.Stdout.WriteString(`{"ready": true, "model": "` + itoa(os.Getpid()) + `"}` + "\n")
		id, _ := readRequest(stdin)
		grandchild := spawnGrandchild()
		_, _ = os.Stdout.WriteString(`{"id": ` + itoa(id) + `, "results": [{"fragment": true, "t_units": [], "action_units": ` + itoa(grandchild) + `}]}` + "\n")
		time.Sleep(time.Hour)
	case "ignore-stdin":
		// Ignores stdin closing, so Close has to kill it.
		ready()
		time.Sleep(time.Hour)
	case "sleep-forever":
		// The grandchild that other modes start. It holds the pipes and never exits.
		time.Sleep(time.Hour)
	case "grandchild-exit":
		// Starts a grandchild that inherits the pipes, then exits before the ready line.
		spawnGrandchild()
		os.Exit(3)
	case "grandchild-hang":
		ready()
		spawnGrandchild()
		// Replies to nothing, and exits when stdin closes, leaving the grandchild behind.
		_, _ = io.Copy(io.Discard, stdin)
	case "hang":
		ready()
		readRequest(stdin)
		// Reads no more and replies to nothing until stdin closes.
		_, _ = io.Copy(io.Discard, stdin)
	default:
		_, _ = os.Stderr.WriteString("unknown fake mode " + mode + "\n")
		os.Exit(9)
	}
}

// spawnGrandchild starts this binary in the sleep-forever mode, with the pipes
// inherited, and returns its PID.
func spawnGrandchild() int {
	exe, err := os.Executable()
	if err != nil {
		os.Exit(7)
	}
	cmd := exec.Command(exe)
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, fakeModeEnv+"=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, fakeModeEnv+"=sleep-forever")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		os.Exit(7)
	}
	return cmd.Process.Pid
}

// serveFake answers one request. It reports false when stdin has ended.
func serveFake(stdin *bufio.Reader) bool {
	return serveFakeWithSpanCheck(stdin, false, false)
}

func serveFakeWithSpanCheck(stdin *bufio.Reader, checkEmptySpans, checkCodeSpans bool) bool {
	req, ok := readRequestData(stdin)
	if !ok {
		return false
	}
	if checkEmptySpans && (len(req.ImmutableSpans) != 2 || req.ImmutableSpans[1] == nil) {
		os.Exit(10)
	}
	if checkCodeSpans &&
		(len(req.CodeSpans) != 1 || len(req.CodeSpans[0]) != 1 ||
			req.CodeSpans[0][0] != (Span{Start: 4, End: 8})) {
		os.Exit(11)
	}
	results := make([]map[string]any, len(req.Sentences))
	for i, sentence := range req.Sentences {
		start := 0
		if len(req.ImmutableSpans) > i {
			start = len(req.ImmutableSpans[i])
		}
		results[i] = map[string]any{
			"fragment":     false,
			"t_units":      []map[string]any{{"clauses": 1, "start": start, "end": len(sentence)}},
			"action_units": i + 1,
		}
	}
	out, _ := json.Marshal(map[string]any{"id": req.ID, "results": results})
	_, _ = os.Stdout.Write(append(out, '\n'))
	return true
}

func readRequest(stdin *bufio.Reader) (int, []string) {
	id, sentences, _ := readRequestLine(stdin)
	return id, sentences
}

func readRequestLine(stdin *bufio.Reader) (int, []string, bool) {
	req, ok := readRequestData(stdin)
	return req.ID, req.Sentences, ok
}

func readRequestData(stdin *bufio.Reader) (request, bool) {
	line, err := stdin.ReadBytes('\n')
	if err != nil {
		return request{}, false
	}
	var req request
	if err := json.Unmarshal(line, &req); err != nil {
		os.Exit(8)
	}
	return req, true
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// fakeConfig runs the test binary as the interpreter in the given mode.
func fakeConfig(t *testing.T, mode string) Config {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable() error = %v", err)
	}
	t.Setenv(fakeModeEnv, mode)
	return Config{Python: exe, StartupTimeout: 20 * time.Second, RequestTimeout: 20 * time.Second}
}

func startFake(t *testing.T, mode string) *Client {
	t.Helper()
	c, err := Start(context.Background(), fakeConfig(t, mode))
	if err != nil {
		t.Fatalf("Start(%s) error = %v", mode, err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestParseReturnsOneResultPerSentence(t *testing.T) {
	c := startFake(t, "ok")
	results, err := c.Parse(context.Background(), []string{"It works!", "Redis"})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	if results[0].Fragment || len(results[0].TUnits) != 1 || results[0].TUnits[0].Clauses != 1 ||
		results[0].TUnits[0].End != len("It works!") || results[0].ActionUnits != 1 {
		t.Fatalf("results[0] = %+v", results[0])
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func TestCapabilitiesDefaultForLegacyReadyLine(t *testing.T) {
	c := startFake(t, "ok")
	got := c.Capabilities()
	if !got.Spacy.Available || got.Spacy.Model != "fake" {
		t.Fatalf("Spacy capability = %+v, want available fake model", got.Spacy)
	}
	if got.Gliner.Available || got.Gliner.Reason == "" {
		t.Fatalf("Gliner capability = %+v, want unavailable with a reason", got.Gliner)
	}
}

func TestCapabilitiesDecodePerModelReadyLine(t *testing.T) {
	got := startFake(t, "capabilities").Capabilities()
	if !got.Spacy.Available || got.Spacy.Model != "spacy-fake" || got.Spacy.Revision != "spacy-rev" {
		t.Fatalf("Spacy capability = %+v", got.Spacy)
	}
	if got.Gliner.Available || got.Gliner.Model != "gliner-fake" ||
		got.Gliner.Revision != "gliner-rev" || got.Gliner.Reason != "no GLiNER" {
		t.Fatalf("Gliner capability = %+v", got.Gliner)
	}
}

func TestParseWithSpansSendsImmutableSpans(t *testing.T) {
	c := startFake(t, "ok")
	spans := [][]Span{{{Start: 3, End: 9}}}
	results, err := c.ParseWithSpans(context.Background(), []string{"We work."}, spans, nil)
	if err != nil {
		t.Fatalf("ParseWithSpans() error = %v", err)
	}
	if got := results[0].TUnits[0].Start; got != 1 {
		t.Fatalf("T-unit start = %d, want fake server to observe one span", got)
	}
}

func TestParseWithSpansSendsCodeSpans(t *testing.T) {
	c := startFake(t, "check-code-spans")
	sentence := "The CODEGateway service forwards traffic to Slack."
	spans := [][]Span{{{Start: 4, End: 8}}}
	if _, err := c.ParseWithSpans(context.Background(), []string{sentence}, nil, spans); err != nil {
		t.Fatalf("ParseWithSpans() error = %v", err)
	}
}

func TestParseWithSpansEncodesMissingSentenceSpansAsEmptyLists(t *testing.T) {
	c := startFake(t, "check-empty-spans")
	spans := [][]Span{{{Start: 10, End: 28}}, nil}
	if _, err := c.ParseWithSpans(context.Background(), []string{"first sentence", "second sentence"}, spans, nil); err != nil {
		t.Fatalf("ParseWithSpans() error = %v", err)
	}
}

func TestParseWithSpansRejectsMisalignedSentenceSpans(t *testing.T) {
	c := startFake(t, "ok")
	if _, err := c.ParseWithSpans(context.Background(), []string{"one", "two"}, [][]Span{{{Start: 0, End: 1}}}, nil); err == nil {
		t.Fatal("ParseWithSpans() error = nil, want sentence/span count error")
	}
}

func TestParseWithSpansRejectsMisalignedCodeSpans(t *testing.T) {
	c := startFake(t, "ok")
	if _, err := c.ParseWithSpans(context.Background(), []string{"one", "two"}, nil, [][]Span{{{Start: 0, End: 1}}}); err == nil ||
		!strings.Contains(err.Error(), "got code spans for 1 sentences, want 2") {
		t.Fatalf("ParseWithSpans() error = %v, want code span count error", err)
	}
	if _, err := c.ParseWithSpans(context.Background(), []string{"one"}, nil, [][]Span{}); err == nil ||
		!strings.Contains(err.Error(), "got code spans for 0 sentences, want 1") {
		t.Fatalf("ParseWithSpans() with empty code spans error = %v, want code span count error", err)
	}
}

func TestParseSecondBatchUsesNextID(t *testing.T) {
	c := startFake(t, "check-ids")
	for range 3 {
		if _, err := c.Parse(context.Background(), []string{"Check the logs."}); err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
	}
}

func TestParseEmptyBatchMakesNoRequest(t *testing.T) {
	c := startFake(t, "ok")
	results, err := c.Parse(context.Background(), nil)
	if err != nil || len(results) != 0 {
		t.Fatalf("Parse(nil) = %v, %v; want no results and no error", results, err)
	}
}

func TestParseSurvivesNoisyStderr(t *testing.T) {
	c := startFake(t, "noisy")
	if _, err := c.Parse(context.Background(), []string{"Run the tests."}); err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
}

func TestStartTimesOutWhenNeverReady(t *testing.T) {
	cfg := fakeConfig(t, "silent")
	cfg.StartupTimeout = 300 * time.Millisecond
	began := time.Now()
	c, err := Start(context.Background(), cfg)
	if err == nil {
		_ = c.Close()
		t.Fatal("Start() error = nil, want a timeout")
	}
	if !strings.Contains(err.Error(), "ready line") {
		t.Fatalf("Start() error = %v, want it to name the ready line", err)
	}
	if elapsed := time.Since(began); elapsed > 10*time.Second {
		t.Fatalf("Start() took %s, want it to stop at the timeout", elapsed)
	}
}

func TestStartCancelsUnreadyProcessWithoutCloseGracePeriod(t *testing.T) {
	cfg := fakeConfig(t, "sleep-before-ready")
	cfg.CloseTimeout = 2 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	began := time.Now()
	client, err := Start(ctx, cfg)
	if client != nil {
		_ = client.Close()
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Start() error = %v, want deadline exceeded", err)
	}
	if elapsed := time.Since(began); elapsed >= time.Second {
		t.Errorf("cancelled Start() took %v, want under one second", elapsed)
	}
}

func TestStartDoesNotSpawnWithCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Start(ctx, Config{Python: "/nonexistent/python"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Start() error = %v, want context canceled before attempting to spawn", err)
	}
}

func TestStartReportsNotReady(t *testing.T) {
	_, err := Start(context.Background(), fakeConfig(t, "not-ready"))
	if err == nil || !strings.Contains(err.Error(), "no model") {
		t.Fatalf("Start() error = %v, want the reported reason", err)
	}
}

func TestStartReportsProcessThatExitsBeforeReady(t *testing.T) {
	_, err := Start(context.Background(), fakeConfig(t, "exit-early"))
	if err == nil || !strings.Contains(err.Error(), "boom at start") {
		t.Fatalf("Start() error = %v, want the exit explanation with stderr", err)
	}
}

func TestStartMissingPythonIsAnError(t *testing.T) {
	_, err := Start(context.Background(), Config{Python: "/nonexistent/python"})
	if err == nil || !strings.Contains(err.Error(), "/nonexistent/python") {
		t.Fatalf("Start() error = %v, want it to name the interpreter", err)
	}
}

func TestStartRejectsEmptyPython(t *testing.T) {
	if _, err := Start(context.Background(), Config{}); err == nil {
		t.Fatal("Start() error = nil, want an error for no interpreter")
	}
}

func TestParseReportsProcessThatExitsDuringRequest(t *testing.T) {
	c := startFake(t, "exit-on-request")
	_, err := c.Parse(context.Background(), []string{"It works!"})
	if err == nil || !strings.Contains(err.Error(), "bad state") {
		t.Fatalf("Parse() error = %v, want the exit explanation with stderr", err)
	}
	if _, again := c.Parse(context.Background(), []string{"It works!"}); again == nil {
		t.Fatal("second Parse() after a failure error = nil, want the same failure")
	}
}

func TestParseReportsGarbageOutput(t *testing.T) {
	c := startFake(t, "garbage")
	_, err := c.Parse(context.Background(), []string{"It works!"})
	if err == nil || !strings.Contains(err.Error(), "bad reply") {
		t.Fatalf("Parse() error = %v, want a bad reply error", err)
	}
}

func TestParseReportsWrongResultCount(t *testing.T) {
	c := startFake(t, "wrong-count")
	_, err := c.Parse(context.Background(), []string{"It works!", "Redis"})
	if err == nil || !strings.Contains(err.Error(), "0 results for 2 sentences") {
		t.Fatalf("Parse() error = %v, want a result count error", err)
	}
}

func TestParseReportsErrorReply(t *testing.T) {
	c := startFake(t, "error-reply")
	_, err := c.Parse(context.Background(), []string{"It works!"})
	if err == nil || !strings.Contains(err.Error(), "malformed request: nope") {
		t.Fatalf("Parse() error = %v, want the sidecar's error", err)
	}
}

func TestParseTimesOutWhenNoReply(t *testing.T) {
	cfg := fakeConfig(t, "hang")
	cfg.RequestTimeout = 300 * time.Millisecond
	c, err := Start(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	began := time.Now()
	_, err = c.Parse(context.Background(), []string{"It works!"})
	if err == nil || !strings.Contains(err.Error(), "within") {
		t.Fatalf("Parse() error = %v, want a timeout", err)
	}
	if elapsed := time.Since(began); elapsed > 10*time.Second {
		t.Fatalf("Parse() took %s, want it to stop at the timeout", elapsed)
	}
}

func TestParseHonoursCancelledContext(t *testing.T) {
	c := startFake(t, "ok")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Parse(ctx, []string{"It works!"}); err == nil {
		t.Fatal("Parse() error = nil, want the cancelled context")
	}
}

func TestCloseIsIdempotent(t *testing.T) {
	c := startFake(t, "ok")
	if err := c.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("second Close() error = %v", err)
	}
}

func TestDecodeReplyRejectsBadTUnits(t *testing.T) {
	line := []byte(`{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 5, "end": 2}]}]}`)
	if _, err := decodeReply(line, 1, 1); err == nil {
		t.Fatal("decodeReply() error = nil, want a bad T-unit error")
	}
}

func TestDecodeReplyRejectsWrongID(t *testing.T) {
	line := []byte(`{"id": 2, "results": []}`)
	if _, err := decodeReply(line, 1, 0); err == nil || !strings.Contains(err.Error(), "want 1") {
		t.Fatalf("decodeReply() error = %v, want an id error", err)
	}
}

func TestDecodeReplyReturnsInlineEnumerations(t *testing.T) {
	line := []byte(`{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 8}], "inline_enumerations": [{"start": 2, "end": 7, "items": 3}]}]}`)
	results, err := decodeReply(line, 1, 1)
	if err != nil {
		t.Fatalf("decodeReply() error = %v", err)
	}
	if len(results) != 1 || len(results[0].InlineEnumerations) != 1 ||
		results[0].InlineEnumerations[0] != (InlineEnumeration{Start: 2, End: 7, Items: 3}) {
		t.Fatalf("inline enumerations = %+v, want [{Start:2 End:7 Items:3}]", results)
	}
}
func TestDecodeReplyReturnsEntitiesAndRootSubject(t *testing.T) {
	line := []byte(`{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 8}], "entities": [{"text": "Teams", "normalized": "teams", "start": 0, "end": 5, "score": 0.91}], "gliner_error": "inference failed", "nsubj_span": {"start": 0, "end": 5}}]}`)
	results, err := decodeReply(line, 1, 1)
	if err != nil {
		t.Fatalf("decodeReply() error = %v", err)
	}
	if len(results) != 1 || len(results[0].Entities) != 1 {
		t.Fatalf("entities = %+v, want one entity span", results)
	}
	wantEntity := EntitySpan{
		Text:       "Teams",
		Normalized: "teams",
		Start:      0,
		End:        5,
		Score:      0.91,
	}
	if got := results[0].Entities[0]; got != wantEntity {
		t.Fatalf("entity = %+v, want %+v", got, wantEntity)
	}
	if got := results[0].NsubjSpan; got == nil || *got != (Span{Start: 0, End: 5}) {
		t.Fatalf("nsubj span = %+v, want {Start:0 End:5}", got)
	}
	if got := results[0].GlinerError; got != "inference failed" {
		t.Fatalf("gliner error = %q, want inference failed", got)
	}
}

func TestDecodeReplyRejectsInvalidInlineEnumeration(t *testing.T) {
	line := []byte(`{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 8}], "inline_enumerations": [{"start": 2, "end": 7, "items": 2}]}]}`)
	if _, err := decodeReply(line, 1, 1); err == nil || !strings.Contains(err.Error(), "bad inline enumeration") {
		t.Fatalf("decodeReply() error = %v, want a bad inline enumeration error", err)
	}
}
func TestTailKeepsTheEnd(t *testing.T) {
	tl := &tail{limit: 4}
	_, _ = tl.Write([]byte("abcdefgh"))
	_, _ = tl.Write([]byte("ij"))
	if got := tl.String(); got != "ghij" {
		t.Fatalf("tail = %q, want %q", got, "ghij")
	}
}

// A grandchild that holds the pipes must not keep Start from returning once the
// sidecar has exited.
func TestStartDoesNotHangWhenAGrandchildHoldsThePipes(t *testing.T) {
	cfg := fakeConfig(t, "grandchild-exit")
	began := time.Now()
	c, err := Start(context.Background(), cfg)
	if err == nil {
		_ = c.Close()
		t.Fatal("Start() error = nil, want the early exit reported")
	}
	if !strings.Contains(err.Error(), "exited") {
		t.Fatalf("Start() error = %v, want the exit reported", err)
	}
	if elapsed := time.Since(began); elapsed > 15*time.Second {
		t.Fatalf("Start() took %s, want it to return within a few seconds", elapsed)
	}
}

// A grandchild that holds the pipes must not keep a timed-out request, or its
// Close, from returning.
func TestParseDoesNotHangWhenAGrandchildHoldsThePipes(t *testing.T) {
	cfg := fakeConfig(t, "grandchild-hang")
	cfg.RequestTimeout = 300 * time.Millisecond
	cfg.CloseTimeout = 300 * time.Millisecond
	c, err := Start(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	began := time.Now()
	_, err = c.Parse(context.Background(), []string{"It works!"})
	if err == nil || !strings.Contains(err.Error(), "within") {
		t.Fatalf("Parse() error = %v, want a timeout", err)
	}
	if elapsed := time.Since(began); elapsed > 15*time.Second {
		t.Fatalf("Parse() took %s, want it to return within a few seconds of the timeout", elapsed)
	}
}

func TestParseSendsBatchesThroughOneProcessAndKeepsOrder(t *testing.T) {
	cfg := fakeConfig(t, "ok")
	cfg.BatchSize = 2
	c, err := Start(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	sentences := []string{"a", "bb", "ccc", "dddd", "eeeee"}
	results, err := c.Parse(context.Background(), sentences)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(results) != len(sentences) {
		t.Fatalf("got %d results, want %d", len(results), len(sentences))
	}
	for i, result := range results {
		if got, want := result.TUnits[0].End, len(sentences[i]); got != want {
			t.Fatalf("results[%d] ends at %d, want %d", i, got, want)
		}
	}
}

func TestDecodeReplyRejectsNonFragmentWithoutTUnits(t *testing.T) {
	line := []byte(`{"id": 1, "results": [{"fragment": false, "t_units": []}]}`)
	if _, err := decodeReply(line, 1, 1); err == nil || !strings.Contains(err.Error(), "no T-unit") {
		t.Fatalf("decodeReply() error = %v, want a missing T-unit error", err)
	}
}

func TestDecodeReplyDecodesAndValidatesControlFlow(t *testing.T) {
	line := []byte(`{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 5}], "control_flow": {"cond_clauses": 2, "max_cond_depth": 2, "else_branches": 1, "retry_loops": 1, "parallel_ops": 1}}]}`)
	results, err := decodeReply(line, 1, 1)
	if err != nil {
		t.Fatalf("decodeReply() error = %v", err)
	}
	want := ControlFlow{CondClauses: 2, MaxCondDepth: 2, ElseBranches: 1, RetryLoops: 1, ParallelOps: 1}
	if results[0].ControlFlow != want {
		t.Fatalf("ControlFlow = %+v, want %+v", results[0].ControlFlow, want)
	}

	for _, field := range []string{"cond_clauses", "when_clauses", "max_cond_depth", "else_branches", "retry_loops", "parallel_ops"} {
		bad := []byte(`{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 5}], "control_flow": {"` + field + `": -1}}]}`)
		if _, err := decodeReply(bad, 1, 1); err == nil || !strings.Contains(err.Error(), "bad control flow") {
			t.Fatalf("decodeReply(negative %s) error = %v, want bad control flow error", field, err)
		}
	}
}

func TestDecodeReplyDecodesAndValidatesStateTransitions(t *testing.T) {
	line := []byte(`{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 5}], "state_transitions": {"from_to": [{"from": {"start": 0, "end": 4}, "to": {"start": 8, "end": 14}}], "to_state": [{"to": {"start": 10, "end": 16}}], "ears_while": [{"state": {"start": 6, "end": 12}}], "lifecycle_ops": [{"state": {"start": 15, "end": 22}}]}}]}`)
	results, err := decodeReply(line, 1, 1)
	if err != nil {
		t.Fatalf("decodeReply() error = %v", err)
	}
	st := results[0].StateTransitions
	if len(st.FromTo) != 1 || st.FromTo[0] != (StateTransitionFromTo{From: Span{Start: 0, End: 4}, To: Span{Start: 8, End: 14}}) {
		t.Fatalf("FromTo = %+v, want [{From:{0 4} To:{8 14}}]", st.FromTo)
	}
	if len(st.ToState) != 1 || st.ToState[0] != (StateTransitionTo{To: Span{Start: 10, End: 16}}) {
		t.Fatalf("ToState = %+v, want [{To:{10 16}}]", st.ToState)
	}
	if len(st.EarsWhile) != 1 || st.EarsWhile[0] != (StateTransitionState{State: Span{Start: 6, End: 12}}) {
		t.Fatalf("EarsWhile = %+v, want [{State:{6 12}}]", st.EarsWhile)
	}
	if len(st.LifecycleOps) != 1 || st.LifecycleOps[0] != (StateTransitionState{State: Span{Start: 15, End: 22}}) {
		t.Fatalf("LifecycleOps = %+v, want [{State:{15 22}}]", st.LifecycleOps)
	}

	badCases := []struct {
		name string
		json string
	}{
		{
			name: "from_to negative start",
			json: `{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 5}], "state_transitions": {"from_to": [{"from": {"start": -1, "end": 4}, "to": {"start": 8, "end": 14}}]}}]}`,
		},
		{
			name: "from_to empty to span",
			json: `{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 5}], "state_transitions": {"from_to": [{"from": {"start": 0, "end": 4}, "to": {"start": 8, "end": 8}}]}}]}`,
		},
		{
			name: "to_state inverted span",
			json: `{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 5}], "state_transitions": {"to_state": [{"to": {"start": 10, "end": 5}}]}}]}`,
		},
		{
			name: "ears_while empty span",
			json: `{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 5}], "state_transitions": {"ears_while": [{"state": {"start": 3, "end": 3}}]}}]}`,
		},
		{
			name: "lifecycle_ops negative start",
			json: `{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 5}], "state_transitions": {"lifecycle_ops": [{"state": {"start": -2, "end": 4}}]}}]}`,
		},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := decodeReply([]byte(tc.json), 1, 1); err == nil || !strings.Contains(err.Error(), "bad state transition") {
				t.Fatalf("decodeReply(%s) error = %v, want bad state transition error", tc.name, err)
			}
		})
	}
}

func TestDecodeReplyDecodesAndValidatesEntityInteractionsAndEntityLabel(t *testing.T) {
	line := []byte(`{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 40}], "entities": [{"text": "User", "normalized": "user", "label": "actor", "start": 0, "end": 4, "score": 0.9}], "entity_interactions": [{"predicate": "send", "subject_span": {"start": 0, "end": 4}, "subject_pronoun": false, "object_spans": [{"start": 11, "end": 22}], "recipient_spans": [{"start": 26, "end": 33}]}]}]}`)
	results, err := decodeReply(line, 1, 1)
	if err != nil {
		t.Fatalf("decodeReply() error = %v", err)
	}
	if len(results[0].Entities) != 1 || results[0].Entities[0].Label != "actor" {
		t.Fatalf("Entities = %+v, want label=actor", results[0].Entities)
	}
	if len(results[0].EntityInteractions) != 1 {
		t.Fatalf("EntityInteractions len = %d, want 1", len(results[0].EntityInteractions))
	}
	ei := results[0].EntityInteractions[0]
	if ei.Predicate != "send" || ei.SubjectPronoun || ei.SubjectSpan == nil || *ei.SubjectSpan != (Span{Start: 0, End: 4}) {
		t.Fatalf("EntityInteraction = %+v", ei)
	}
	if len(ei.ObjectSpans) != 1 || ei.ObjectSpans[0] != (Span{Start: 11, End: 22}) {
		t.Fatalf("ObjectSpans = %+v", ei.ObjectSpans)
	}
	if len(ei.RecipientSpans) != 1 || ei.RecipientSpans[0] != (Span{Start: 26, End: 33}) {
		t.Fatalf("RecipientSpans = %+v", ei.RecipientSpans)
	}

	badCases := []struct {
		name string
		json string
	}{
		{
			name: "negative subject_span",
			json: `{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 5}], "entity_interactions": [{"predicate": "send", "subject_span": {"start": -1, "end": 4}}]}]}`,
		},
		{
			name: "empty object_span",
			json: `{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 5}], "entity_interactions": [{"predicate": "send", "object_spans": [{"start": 4, "end": 4}]}]}]}`,
		},
		{
			name: "inverted recipient_span",
			json: `{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 5}], "entity_interactions": [{"predicate": "send", "recipient_spans": [{"start": 10, "end": 5}]}]}]}`,
		},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := decodeReply([]byte(tc.json), 1, 1); err == nil || !strings.Contains(err.Error(), "bad entity interaction") {
				t.Fatalf("decodeReply(%s) error = %v, want bad entity interaction error", tc.name, err)
			}
		})
	}
}

func TestDecodeReplyForSentencesRejectsOutOfRangeEntityInteractionSpans(t *testing.T) {
	sentence := "API Gateway calls Auth Service."
	// Byte length != rune length sentence to verify rune-based bounds.
	unicodeSentence := "API Gateway — calls Auth Service."
	badCases := []struct {
		name     string
		sentence string
		json     string
	}{
		{
			name:     "object_span beyond sentence end",
			sentence: sentence,
			json:     `{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 31}], "entity_interactions": [{"predicate": "call", "subject_span": {"start": 0, "end": 11}, "object_spans": [{"start": 18, "end": 9999}]}]}]}`,
		},
		{
			name:     "subject_span beyond sentence end",
			sentence: sentence,
			json:     `{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 31}], "entity_interactions": [{"predicate": "call", "subject_span": {"start": 0, "end": 32}, "object_spans": [{"start": 18, "end": 30}]}]}]}`,
		},
		{
			name:     "recipient_span beyond unicode rune length",
			sentence: unicodeSentence,
			json:     `{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 33}], "entity_interactions": [{"predicate": "call", "subject_span": {"start": 0, "end": 11}, "recipient_spans": [{"start": 20, "end": 34}]}]}]}`,
		},
		{
			name:     "negative predicate_group",
			sentence: sentence,
			json:     `{"id": 1, "results": [{"fragment": false, "t_units": [{"clauses": 1, "start": 0, "end": 31}], "entity_interactions": [{"predicate": "call", "predicate_group": -1, "subject_span": {"start": 0, "end": 11}, "object_spans": [{"start": 18, "end": 30}]}]}]}`,
		},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := decodeReplyForSentences([]byte(tc.json), 1, []string{tc.sentence}); err == nil || !strings.Contains(err.Error(), "bad entity interaction") {
				t.Fatalf("decodeReplyForSentences(%s) error = %v, want bad entity interaction error", tc.name, err)
			}
		})
	}
}

func TestReasonTextKeepsLastLineCollapsedAndClipped(t *testing.T) {
	traceback := "Traceback (most recent call last):\n  File \"x.py\", line 1\n\nValueError:   bad \t thing\n\n"
	if got, want := reasonText(traceback), "ValueError: bad thing"; got != want {
		t.Fatalf("reasonText() = %q, want %q", got, want)
	}
	long := reasonText(strings.Repeat("é", 300))
	if len(long) > reasonLimit || !utf8.ValidString(long) {
		t.Fatalf("reasonText() gave %d bytes, valid UTF-8 %v; want at most %d valid bytes", len(long), utf8.ValidString(long), reasonLimit)
	}
}

func TestClientReportsItsTransportAndExit(t *testing.T) {
	c := startFake(t, "ok")
	if !c.Private() {
		t.Fatal("a subprocess client is private to its owner")
	}
	if c.Exited() {
		t.Fatal("a running subprocess has not exited")
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if !c.Exited() {
		t.Fatal("a closed subprocess has exited")
	}
}

func TestClientNoticesAnIdleSubprocessThatDied(t *testing.T) {
	cfg := fakeConfig(t, "exit-after-ready")
	c, err := Start(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	deadline := time.Now().Add(10 * time.Second)
	for !c.Exited() {
		if time.Now().After(deadline) {
			t.Fatal("the exit of an idle subprocess was never noticed")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestReuseKeyChangesWithInterpreterRevisionAndModelCache(t *testing.T) {
	base := Config{Python: "/venv/bin/python", Revision: "2"}
	key := base.ReuseKey()
	if key != (Config{Python: "/venv/bin/python", Revision: "2"}).ReuseKey() {
		t.Fatal("an unchanged configuration must keep its key")
	}
	cache := hostenv.New("", map[string]string{"SESAME_MODEL_CACHE": "/models"})
	for name, other := range map[string]Config{
		"interpreter": {Python: "/other/python", Revision: "2"},
		"revision":    {Python: "/venv/bin/python", Revision: "3"},
		"cache":       {Python: "/venv/bin/python", Revision: "2", Env: &cache},
	} {
		if other.ReuseKey() == key {
			t.Errorf("a changed %s must change the key", name)
		}
	}
}
