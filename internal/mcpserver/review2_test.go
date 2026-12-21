package mcpserver_test

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
)

// A request that fails its page or selector checks returns the tool error. It
// never prompts and never starts a download.
func TestInvalidIndexStartOrSelectorNeverPromptsOrInstalls(t *testing.T) {
	const doubled = "# Same\n\nOne sentence here.\n\n# Same\n\nAnother sentence here.\n"
	for _, tc := range []struct {
		name string
		mode string
		meta string
		args string
		want string
	}{
		{"index_start past the end, ask", "ask", promptMeta, `{"name":"measure_document","arguments":{"text":"# A\n\nOne two three.\n","index_start":99}}`, "index_start 99 is outside"},
		{"index_start negative, always", "always", noPromptMeta, `{"name":"measure_document","arguments":{"text":"# A\n\nOne two three.\n","index_start":-1}}`, "index_start -1 is outside"},
		{"unknown position, ask", "ask", promptMeta, `{"name":"measure_sections","arguments":{"text":"# A\n\nOne two three.\n","sections":[7]}}`, "position 7 is outside"},
		{"unknown heading, always", "always", noPromptMeta, `{"name":"measure_sections","arguments":{"text":"# A\n\nOne two three.\n","sections":["Nope"]}}`, "no Section has the heading"},
		{"ambiguous heading, ask", "ask", promptMeta, fmt.Sprintf(`{"name":"measure_sections","arguments":{"text":%q,"sections":["Same"]}}`, doubled), "matches 2 Sections"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			vars, _ := setupVars(t, tc.mode)
			installer := newInstaller()
			t.Cleanup(func() { installer.finish(t) })
			h := setupHost(t, vars, installer, nil)
			h.callMeta("server/discover", `{}`, tc.meta)
			response := h.callMeta("tools/call", tc.args, tc.meta)
			requireNoPrompt(t, response)
			requireDenied(t, response, tc.want)
			if got := installer.calls.Load(); got != 0 {
				t.Fatalf("launches = %d, want 0", got)
			}
		})
	}
}

// Selectors that repeat one oversized Section must not make the server build and
// marshal candidates of that Section thousands of times over.
func TestMeasureSectionsBoundsAllocationBeforeMarshalingCandidates(t *testing.T) {
	h := protocolHost(t, true, isolated(t), nil)
	heading := strings.Repeat("h", 21000)
	selectors := make([]any, 12000)
	for i := range selectors {
		selectors[i] = 0
	}
	args := map[string]any{"text": markedDocument([]string{heading}), "sections": selectors}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	line := callSections(t, h, true, args)
	runtime.ReadMemStats(&after)
	requireWithinLimits(t, line)
	if !gjson.Get(line, "result.isError").Bool() {
		t.Fatalf("want a size error, got %.300s", line)
	}
	if grown := after.TotalAlloc - before.TotalAlloc; grown > 64<<20 {
		t.Errorf("the call allocated %d MiB; candidate building is not bounded", grown>>20)
	}
}

// Resolving many heading selectors must not rescan the Document for each one.
func TestHeadingSelectorsAreIndexedOnce(t *testing.T) {
	const count = 150000
	selectors := make([]mcpserver.Selector, count)
	for i := range selectors {
		selectors[i] = mcpserver.Selector{Heading: fmt.Sprintf("Heading %d", i)}
	}
	start := time.Now()
	positions, err := mcpserver.ResolveSelectorsForTest(count, selectors)
	if err != nil {
		t.Fatal(err)
	}
	if len(positions) != count || positions[count-1] != count-1 {
		t.Fatalf("resolved %d positions, last %d", len(positions), positions[len(positions)-1])
	}
	// A rescan per selector makes over 10^10 comparisons. Indexing takes
	// milliseconds. The bound is generous so a slow machine cannot flake it.
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("resolving %d selectors took %v; the Document is rescanned per selector", count, elapsed)
	}
}

// One approval is one installation attempt. After the attempt, an identical
// retry asks again.
func TestAnApprovalIsConsumedByTheAttemptItStarted(t *testing.T) {
	vars, root := setupVars(t, "ask")
	installer := newInstaller()
	t.Cleanup(func() { installer.finish(t) })
	h := setupHost(t, vars, installer, nil)
	h.callMeta("server/discover", `{}`, promptMeta)
	call := measureCall{"measure_document"}
	state := requirePrompt(t, h.callMeta("tools/call", call.params(""), promptMeta))
	retry := call.retry(state, "accept", true)
	requireStage(t, h.callMeta("tools/call", retry, promptMeta), "installing")
	installer.finish(t)
	if got := installer.calls.Load(); got != 1 {
		t.Fatalf("launches = %d, want 1", got)
	}
	// The managed files are lost later.
	python := syntaxsidecar.VenvPythonFor(syntaxsidecar.GOOS, filepath.Join(root, "sidecar", ".venv"))
	if err := os.Remove(python); err != nil {
		t.Fatal(err)
	}
	fresh := requirePrompt(t, h.callMeta("tools/call", retry, promptMeta))
	if got := installer.calls.Load(); got != 1 {
		t.Fatalf("a replayed approval launched again: launches = %d", got)
	}
	// The new question can be answered, once.
	requireStage(t, h.callMeta("tools/call", call.retry(fresh, "accept", true), promptMeta), "installing")
	if got := installer.calls.Load(); got != 2 {
		t.Fatalf("launches = %d, want 2 after a fresh approval", got)
	}
}

// Whoever sees a finished call span also sees the finished accounting of that
// attempt: the active count is back down and the completion is counted.
func TestAFinishedSpanImpliesFinishedAccounting(t *testing.T) {
	r, wire := newRig()
	h := protocolHost(t, true, isolated(t), wire)
	done := make(chan struct{})
	defer close(done)
	violation := make(chan string, 1)
	go func() {
		seen := 0
		for {
			select {
			case <-done:
				return
			default:
			}
			spans := len(r.callSpans())
			if spans > seen {
				seen = spans
				collected := r.collect(t)
				if got := sumOf(t, collected, metricCalls, nil); got < int64(spans) {
					select {
					case violation <- fmt.Sprintf("%d spans ended but %d calls counted", spans, got):
					default:
					}
					return
				}
			}
		}
	}()
	for i := 0; i < 40; i++ {
		call(t, h, true, "list_target_values", `{}`)
	}
	select {
	case msg := <-violation:
		t.Fatal(msg)
	default:
	}
}
