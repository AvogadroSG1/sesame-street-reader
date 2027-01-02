package mcpserver_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tidwall/gjson"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	oteltrace "go.opentelemetry.io/otel/trace"

	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
)

// The names below are typed from decision 19, never read from the server.
const (
	metricCalls    = "ssr.mcp.calls"
	metricActive   = "ssr.mcp.calls.active"
	metricDuration = "mcp.server.operation.duration"
	metricResult   = "ssr.mcp.result.size"
	metricText     = "ssr.mcp.text.size"

	keyMethod  = "mcp.method.name"
	keyTool    = "gen_ai.tool.name"
	keyOutcome = "ssr.mcp.outcome"
	keyError   = "error.type"
)

// rig records what one server sends to its tracer and meter, in memory.
type rig struct {
	spans  *tracetest.InMemoryExporter
	reader *sdkmetric.ManualReader
}

// newRig returns a rig and the Config change that wires a server to it.
func newRig() (*rig, func(*mcpserver.Config)) {
	r := &rig{spans: tracetest.NewInMemoryExporter(), reader: sdkmetric.NewManualReader()}
	tracerProvider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(r.spans))
	meterProvider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(r.reader))
	return r, func(cfg *mcpserver.Config) {
		cfg.Tracer = tracerProvider.Tracer("test")
		cfg.Meter = meterProvider.Meter("test")
	}
}

func chain(tunes ...func(*mcpserver.Config)) func(*mcpserver.Config) {
	return func(cfg *mcpserver.Config) {
		for _, tune := range tunes {
			if tune != nil {
				tune(cfg)
			}
		}
	}
}

// callSpans are the root spans of the tool attempts, in the order they ended.
func (r *rig) callSpans() tracetest.SpanStubs {
	var roots tracetest.SpanStubs
	for _, span := range r.spans.GetSpans() {
		if strings.HasPrefix(span.Name, "tools/call ") {
			roots = append(roots, span)
		}
	}
	return roots
}

// childSpans are every other span the attempts started.
func (r *rig) childSpans() tracetest.SpanStubs {
	var children tracetest.SpanStubs
	for _, span := range r.spans.GetSpans() {
		if !strings.HasPrefix(span.Name, "tools/call ") {
			children = append(children, span)
		}
	}
	return children
}

func (r *rig) collect(t *testing.T) metricdata.ResourceMetrics {
	t.Helper()
	var collected metricdata.ResourceMetrics
	if err := r.reader.Collect(context.Background(), &collected); err != nil {
		t.Fatal(err)
	}
	return collected
}

func findMetric(collected metricdata.ResourceMetrics, name string) (metricdata.Metrics, bool) {
	for _, scope := range collected.ScopeMetrics {
		for _, m := range scope.Metrics {
			if m.Name == name {
				return m, true
			}
		}
	}
	return metricdata.Metrics{}, false
}

func attrString(set attribute.Set, key string) string {
	value, _ := set.Value(attribute.Key(key))
	return value.AsString()
}

// sumOf adds the data points of a Sum metric that carry every given attribute.
func sumOf(t *testing.T, collected metricdata.ResourceMetrics, name string, want map[string]string) int64 {
	t.Helper()
	m, ok := findMetric(collected, name)
	if !ok {
		return 0
	}
	sum, ok := m.Data.(metricdata.Sum[int64])
	if !ok {
		t.Fatalf("%s is %T, want an int64 sum", name, m.Data)
	}
	var total int64
	for _, point := range sum.DataPoints {
		matches := true
		for key, value := range want {
			if attrString(point.Attributes, key) != value {
				matches = false
			}
		}
		if matches {
			total += point.Value
		}
	}
	return total
}

// histogramOf returns the sample count and sum of an integer or float histogram
// across every data point.
func histogramOf(t *testing.T, collected metricdata.ResourceMetrics, name string) (count uint64, sum float64) {
	t.Helper()
	m, ok := findMetric(collected, name)
	if !ok {
		return 0, 0
	}
	switch data := m.Data.(type) {
	case metricdata.Histogram[int64]:
		for _, point := range data.DataPoints {
			count += point.Count
			sum += float64(point.Sum)
		}
	case metricdata.Histogram[float64]:
		for _, point := range data.DataPoints {
			count += point.Count
			sum += point.Sum
		}
	default:
		t.Fatalf("%s is %T, want a histogram", name, m.Data)
	}
	return count, sum
}

func attrMap(kvs []attribute.KeyValue) map[string]string {
	out := map[string]string{}
	for _, kv := range kvs {
		out[string(kv.Key)] = kv.Value.String()
	}
	return out
}

// toolCalls are independent calls and the short tuning wait on a started session.
func toolCalls() []struct{ tool, arguments string } {
	return []struct{ tool, arguments string }{
		{"measure_document", `{"text":"# One\n\nShort sentence here."}`},
		{"measure_sections", `{"text":"# One\n\nShort sentence here.","sections":[0]}`},
		{"list_target_values", `{"path":"."}`},
		{"list_vocabulary_sets", `{"directory":"."}`},
		{"update_target_values", `{"scope":"user","set":{"mean_sentence_length":15}}`},
		{"read_workflow", `{}`},
		{"start_tuning_session", `{}`},
		{"await_tuning_action", `{"timeout_ms":1}`},
	}
}

func call(t *testing.T, h *host, modern bool, tool, arguments string) string {
	t.Helper()
	return h.call("tools/call", fmt.Sprintf(`{"name":%q,"arguments":%s}`, tool, arguments), modern)
}

func TestEachToolAttemptExportsOneIndependentRootSpanAndFiveMeasurements(t *testing.T) {
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			r, wire := newRig()
			h := protocolHost(t, protocol.modern, isolated(t), chain(wire, func(cfg *mcpserver.Config) {
				cfg.OpenTuningBrowser = func(string) error { return nil }
			}))
			var resultBytes, textBytes int
			calls := toolCalls()
			for _, c := range calls {
				line := call(t, h, protocol.modern, c.tool, c.arguments)
				if gjson.Get(line, "result.isError").Bool() {
					t.Fatalf("%s failed: %.300s", c.tool, line)
				}
				result, text := rawSizes(line)
				resultBytes += result
				textBytes += text
			}

			spans := r.callSpans()
			if len(spans) != len(calls) {
				t.Fatalf("%d spans, want %d: one per attempt", len(spans), len(calls))
			}
			seen := map[oteltrace.TraceID]bool{}
			for i, span := range spans {
				tool := calls[i].tool
				if span.Name != "tools/call "+tool {
					t.Errorf("span %d name = %q, want %q", i, span.Name, "tools/call "+tool)
				}
				if span.SpanKind != oteltrace.SpanKindServer || span.Parent.IsValid() || len(span.Links) != 0 || len(span.Events) != 0 {
					t.Errorf("span %q: kind %v parent %v links %d events %d, want an independent SERVER root", span.Name, span.SpanKind, span.Parent.IsValid(), len(span.Links), len(span.Events))
				}
				if seen[span.SpanContext.TraceID()] {
					t.Errorf("span %q shares a trace", span.Name)
				}
				seen[span.SpanContext.TraceID()] = true
				want := map[string]string{keyMethod: "tools/call", keyTool: tool, keyOutcome: "complete"}
				if got := attrMap(span.Attributes); fmt.Sprint(got) != fmt.Sprint(want) {
					t.Errorf("span %q attributes = %v, want %v", span.Name, got, want)
				}
				if span.Status.Code != 0 || span.Status.Description != "" {
					t.Errorf("span %q status = %+v, want unset", span.Name, span.Status)
				}
			}

			collected := r.collect(t)
			for _, c := range calls {
				if got := sumOf(t, collected, metricCalls, map[string]string{keyMethod: "tools/call", keyTool: c.tool, keyOutcome: "complete"}); got != 1 {
					t.Errorf("%s completed calls = %d, want 1", c.tool, got)
				}
			}
			if got := sumOf(t, collected, metricCalls, nil); got != int64(len(calls)) {
				t.Errorf("completed calls = %d, want %d", got, len(calls))
			}
			active, ok := findMetric(collected, metricActive)
			if !ok {
				t.Fatalf("%s is missing", metricActive)
			}
			for _, point := range active.Data.(metricdata.Sum[int64]).DataPoints {
				if point.Value != 0 {
					t.Errorf("active calls %v = %d, want 0", attrMap(point.Attributes.ToSlice()), point.Value)
				}
				if _, has := point.Attributes.Value(attribute.Key(keyOutcome)); has {
					t.Errorf("the active counter carries an outcome")
				}
			}
			if count, sum := histogramOf(t, collected, metricDuration); count != uint64(len(calls)) || sum <= 0 {
				t.Errorf("duration samples = %d (sum %v), want %d positive", count, sum, len(calls))
			}
			if count, sum := histogramOf(t, collected, metricResult); count != uint64(len(calls)) || int(sum) != resultBytes {
				t.Errorf("result size samples = %d sum %v, want %d samples summing to the raw %d bytes", count, sum, len(calls), resultBytes)
			}
			if count, sum := histogramOf(t, collected, metricText); count != uint64(len(calls)) || int(sum) != textBytes {
				t.Errorf("text size samples = %d sum %v, want %d samples summing to the raw %d text bytes", count, sum, len(calls), textBytes)
			}
			if m, _ := findMetric(collected, metricDuration); m.Unit != "s" {
				t.Errorf("duration unit = %q, want s", m.Unit)
			}
			for name, unit := range map[string]string{metricCalls: "{call}", metricActive: "{call}", metricResult: "By", metricText: "By"} {
				if m, _ := findMetric(collected, name); m.Unit != unit {
					t.Errorf("%s unit = %q, want %q", name, m.Unit, unit)
				}
			}
		})
	}
}

// outcomeCase is one attempt and the outcome decision 19 assigns it.
type outcomeCase struct {
	name    string
	tool    string
	wantTag string
	// wantName is the span name suffix when it differs from tool.
	wantName string
	failed   bool
}

func TestEveryOutcomeIsClassifiedFromTypedSignals(t *testing.T) {
	bigHeading := "# " + strings.Repeat("x", 70000) + "\n\nOne two three.\n"
	manySections := sectionsText(longHeadings(60, 1000))
	cases := []outcomeCase{
		{name: "complete", tool: "measure_document", wantTag: "complete"},
		{name: "index first page", tool: "measure_document", wantTag: "index_page"},
		{name: "index last page", tool: "measure_document", wantTag: "index_page"},
		{name: "index that fits stays complete", tool: "measure_document", wantTag: "complete"},
		{name: "size error", tool: "measure_document", wantTag: "size_error", failed: true},
		{name: "validation failure", tool: "measure_document", wantTag: "tool_error", failed: true},
		{name: "ambiguous headings stay tool errors", tool: "measure_sections", wantTag: "tool_error", failed: true},
		{name: "unknown tool", tool: "unknown_tool_zz", wantTag: "protocol_error", wantName: "unknown", failed: true},
		{name: "partial detail", tool: "measure_sections", wantTag: "sections_omitted"},
	}
	arguments := map[string]string{
		"complete":                            `{"text":"# One\n\nShort sentence here."}`,
		"index first page":                    mustJSON(t, map[string]any{"text": manySections}),
		"index last page":                     mustJSON(t, map[string]any{"text": manySections}),
		"index that fits stays complete":      `{"text":"# One\n\nShort sentence here.\n\n# Two\n\nAnother one."}`,
		"size error":                          mustJSON(t, map[string]any{"text": bigHeading}),
		"validation failure":                  `{"path":7}`,
		"ambiguous headings stay tool errors": `{"text":"# Same\n\nOne.\n\n# Same\n\nTwo.","sections":["Same"]}`,
		"unknown tool":                        `{"text":"UNKNOWN-TOOL-ARGUMENT"}`,
		"partial detail":                      mustJSON(t, map[string]any{"text": paddedSections(3, 0), "sections": requestAll(3)}),
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, wire := newRig()
			h := protocolHost(t, true, isolated(t), wire)
			line := call(t, h, true, tc.tool, arguments[tc.name])
			if tc.name == "partial detail" {
				// The result size differs by OS, so search for a padding that
				// leaves room for some Sections and not for all of them.
				for pad := 50000; pad <= 65000; pad += 500 {
					r, wire = newRig()
					tune := chain(wire, func(cfg *mcpserver.Config) { cfg.ResultMeta = map[string]any{"padding": strings.Repeat("m", pad)} })
					h = protocolHost(t, true, isolated(t), tune)
					line = call(t, h, true, tc.tool, arguments[tc.name])
					if gjson.Get(line, "result.structuredContent.omitted_positions").Exists() {
						break
					}
				}
			}
			if tc.name == "index last page" {
				line = callIndex(t, h, true, manySections, intp(0))
				next := int(gjson.Get(line, "result.structuredContent.next_index_start").Int())
				for gjson.Get(line, "result.structuredContent.next_index_start").Exists() {
					line = callIndex(t, h, true, manySections, intp(next))
					next = int(gjson.Get(line, "result.structuredContent.next_index_start").Int())
				}
			}
			if tc.name == "partial detail" && !gjson.Get(line, "result.structuredContent.omitted_positions").Exists() {
				t.Fatalf("the fixture was meant to omit Sections: %.300s", line)
			}
			spans := r.callSpans()
			last := spans[len(spans)-1]
			wantName := tc.tool
			if tc.wantName != "" {
				wantName = tc.wantName
			}
			if last.Name != "tools/call "+wantName {
				t.Fatalf("span name = %q, want %q", last.Name, "tools/call "+wantName)
			}
			got := attrMap(last.Attributes)
			if got[keyOutcome] != tc.wantTag || got[keyTool] != wantName {
				t.Fatalf("attributes = %v, want outcome %q and tool %q", got, tc.wantTag, wantName)
			}
			if tc.failed {
				if last.Status.Code != 1 || last.Status.Description != "" || got[keyError] != tc.wantTag {
					t.Errorf("status = %+v error.type = %q, want Error, empty description and %q", last.Status, got[keyError], tc.wantTag)
				}
			} else if last.Status.Code != 0 || got[keyError] != "" {
				t.Errorf("status = %+v error.type = %q, want unset", last.Status, got[keyError])
			}
			collected := r.collect(t)
			if sumOf(t, collected, metricCalls, map[string]string{keyOutcome: tc.wantTag, keyTool: wantName}) < 1 {
				t.Errorf("no completed call is labelled %s", tc.wantTag)
			}
			if tc.wantTag == "protocol_error" {
				if count, _ := histogramOf(t, collected, metricResult); count != 0 {
					t.Errorf("a JSON-RPC error has no result, yet %d result sizes were recorded", count)
				}
				if count, _ := histogramOf(t, collected, metricDuration); count != 1 {
					t.Errorf("duration samples = %d, want 1", count)
				}
			}
		})
	}
}

func TestConsentPromptIsInputRequiredWithResultSizeOnly(t *testing.T) {
	r, wire := newRig()
	vars, _ := setupVars(t, "ask")
	installer := newInstaller()
	t.Cleanup(func() { installer.finish(t) })
	h := setupHost(t, vars, installer, wire)
	h.callMeta("server/discover", `{}`, promptMeta)
	first := h.callMeta("tools/call", measureCall{"measure_document"}.params(""), promptMeta)
	state := requirePrompt(t, first)

	spans := r.callSpans()
	got := attrMap(spans[len(spans)-1].Attributes)
	if got[keyOutcome] != "input_required" || spans[len(spans)-1].Status.Code != 0 {
		t.Fatalf("first attempt = %v status %+v, want input_required with unset status", got, spans[len(spans)-1].Status)
	}
	collected := r.collect(t)
	count, sum := histogramOf(t, collected, metricResult)
	if count != 1 || int(sum) != len(gjson.Get(first, "result").Raw) {
		t.Errorf("result size = %d samples, %v bytes, want the raw %d", count, sum, len(gjson.Get(first, "result").Raw))
	}
	if textCount, _ := histogramOf(t, collected, metricText); textCount != 0 {
		t.Errorf("a prompt has no text, yet %d text samples were recorded", textCount)
	}

	// The retry is its own attempt with its own trace and outcome.
	h.callMeta("tools/call", measureCall{"measure_document"}.retry(state, "decline", false), promptMeta)
	spans = r.callSpans()
	if len(spans) != 2 || spans[0].SpanContext.TraceID() == spans[1].SpanContext.TraceID() {
		t.Fatalf("the retry must be a second independent trace, got %d spans", len(spans))
	}
	if got := attrMap(spans[1].Attributes)[keyOutcome]; got != "complete" {
		t.Errorf("retry outcome = %q, want complete", got)
	}
}

func TestSizesCountTheFinalReplacementErrorOnly(t *testing.T) {
	r, wire := newRig()
	h := protocolHost(t, true, isolated(t), wire)
	line := call(t, h, true, "measure_document", mustJSON(t, map[string]any{"text": "# " + strings.Repeat("x", 70000) + "\n\nOne.\n"}))
	if !gjson.Get(line, "result.isError").Bool() {
		t.Fatalf("want a size error, got %.200s", line)
	}
	count, sum := histogramOf(t, r.collect(t), metricResult)
	rawResult, rawText := rawSizes(line)
	if count != 1 || int(sum) != rawResult || rawResult > resultLimit {
		t.Errorf("result size = %d samples, %v bytes; the raw replacement is %d", count, sum, rawResult)
	}
	if _, textSum := histogramOf(t, r.collect(t), metricText); int(textSum) != rawText {
		t.Errorf("text size = %v, want the raw %d", textSum, rawText)
	}
}

// holdingMeasure blocks a measurement until its context ends or release closes.
type holdingMeasure struct {
	entered chan string
	release chan struct{}
}

func (m *holdingMeasure) measure(ctx context.Context, opts measure.Options, in measure.Input) (measure.Result, error) {
	m.entered <- string(in.Source)
	if strings.Contains(string(in.Source), "hold until cancelled") {
		<-ctx.Done()
		return measure.Result{}, ctx.Err()
	}
	select {
	case <-m.release:
	case <-ctx.Done():
		return measure.Result{}, ctx.Err()
	}
	return measure.Measure(ctx, opts, in)
}

func waitFor(t *testing.T, what string, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestActiveCallsRiseToTwoAndOnlyTheCancelledAttemptReportsCancelled(t *testing.T) {
	r, wire := newRig()
	held := &holdingMeasure{entered: make(chan string, 4), release: make(chan struct{})}
	h := protocolHost(t, true, isolated(t), chain(wire, func(cfg *mcpserver.Config) { cfg.Measure = held.measure }))

	send := func(id int, text string) {
		params := fmt.Sprintf(`{"name":"measure_document","arguments":{"text":%q}}`, text)
		line := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"_meta":%s,%s`, id, modernMeta, strings.TrimPrefix(params, "{"))
		if _, err := h.in.Write([]byte(line + "}\n")); err != nil {
			t.Fatal(err)
		}
	}
	send(101, "# A\n\nhold until cancelled")
	send(102, "# B\n\nThe sibling completes.")
	<-held.entered
	<-held.entered
	active := func() int64 {
		return sumOf(t, r.collect(t), metricActive, map[string]string{keyTool: "measure_document"})
	}
	if got := active(); got != 2 {
		t.Fatalf("active calls = %d, want 2", got)
	}
	if _, err := h.in.Write([]byte(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":101,"reason":"CANCEL-REASON-MARKER"}}` + "\n")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the cancelled attempt to finish", func() bool { return len(r.callSpans()) == 1 })
	if got := active(); got != 1 {
		t.Fatalf("active calls after the cancel = %d, want 1", got)
	}
	if got := attrMap(r.callSpans()[0].Attributes)[keyOutcome]; got != "cancelled" {
		t.Fatalf("cancelled attempt outcome = %q, want cancelled", got)
	}
	if status := r.callSpans()[0].Status; status.Code != 0 {
		t.Errorf("a cancelled attempt has status %+v, want unset", status)
	}
	close(held.release)
	waitFor(t, "the sibling to finish", func() bool { return len(r.callSpans()) == 2 })
	if got := active(); got != 0 {
		t.Fatalf("active calls at the end = %d, want 0", got)
	}
	if got := attrMap(r.callSpans()[1].Attributes)[keyOutcome]; got != "complete" {
		t.Errorf("sibling outcome = %q, want complete", got)
	}
	collected := r.collect(t)
	if got := sumOf(t, collected, metricCalls, map[string]string{keyOutcome: "cancelled"}); got != 1 {
		t.Errorf("cancelled calls = %d, want 1", got)
	}
	if count, _ := histogramOf(t, collected, metricDuration); count != 2 {
		t.Errorf("duration samples = %d, want 2", count)
	}
	if strings.Contains(fmt.Sprint(r.callSpans()), "CANCEL-REASON-MARKER") {
		t.Errorf("the cancellation reason reached a span")
	}
}

func TestACommittedEditSurvivesADisconnectAndIsRecordedOnce(t *testing.T) {
	r, wire := newRig()
	vars := isolated(t)
	h := startHost(t, t.TempDir(), vars, wire)
	line := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"_meta":%s,"name":"update_target_values","arguments":{"scope":"user","set":{"mean_sentence_length":15}}}}`, modernMeta)
	if _, err := h.in.Write([]byte(line + "\n")); err != nil {
		t.Fatal(err)
	}
	// Hang up as soon as the edit is committed, without reading the answer.
	saved := filepath.Join(vars["XDG_CONFIG_HOME"], "sesame-street-reader", "cogload-preferences.toml")
	waitFor(t, "the edit to be committed", func() bool { _, err := os.Stat(saved); return err == nil })
	_ = h.in.Close()
	select {
	case <-h.done:
	case <-time.After(30 * time.Second):
		t.Fatal("the server did not stop after the host disconnected")
	}
	spans := r.callSpans()
	if len(spans) != 1 {
		t.Fatalf("%d spans after the disconnect, want exactly 1", len(spans))
	}
	if got := attrMap(spans[0].Attributes)[keyOutcome]; got != "complete" {
		t.Errorf("outcome = %q, want the prepared outcome complete", got)
	}
	if got := sumOf(t, r.collect(t), metricCalls, nil); got != 1 {
		t.Errorf("completed calls = %d, want 1", got)
	}
	contents, err := os.ReadFile(saved)
	if err != nil {
		t.Fatalf("the committed edit is not saved: %v", err)
	}
	if !strings.Contains(string(contents), "mean_sentence_length = 15.0") {
		t.Errorf("saved preferences = %q, want mean_sentence_length = 15.0", contents)
	}
}

func TestNoPrivateContentOrIncomingTraceContextReachesATelemetrySignal(t *testing.T) {
	r, wire := newRig()
	vars := isolated(t)
	h := protocolHost(t, true, vars, wire)
	const marker = "PRIVATE-MARKER-7f3a"
	incoming := "0af7651916cd43dd8448eb211c80319c"
	meta := `{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{},"traceparent":"00-` + incoming + `-b7ad6b7169203331-01","baggage":"k=` + marker + `"}`
	send := func(params string) {
		t.Helper()
		h.callMeta("tools/call", params, meta)
	}
	send(fmt.Sprintf(`{"name":"measure_document","arguments":{"text":"# %s heading\n\n%s sentence."}}`, marker, marker))
	send(fmt.Sprintf(`{"name":"measure_document","arguments":{"path":"%s/missing.md"}}`, marker))
	send(fmt.Sprintf(`{"name":"update_target_values","arguments":{"scope":"user","set":{"%s":3}}}`, marker))
	send(fmt.Sprintf(`{"name":"%s-tool","arguments":{"text":"%s"}}`, marker, marker))
	send(fmt.Sprintf(`{"name":"list_target_values","arguments":{"path":"%s"}}`, marker))
	send(fmt.Sprintf(`{"name":"measure_sections","arguments":{"text":"# a\n\nb.","sections":["%s"]}}`, marker))

	allowed := map[string]bool{keyMethod: true, keyTool: true, keyOutcome: true, keyError: true}
	for _, span := range r.callSpans() {
		if span.Name != "tools/call unknown" && !strings.HasPrefix(span.Name, "tools/call ") {
			t.Errorf("span name %q", span.Name)
		}
		if span.SpanContext.TraceID().String() == incoming || span.Parent.IsValid() || len(span.Links) != 0 || len(span.Events) != 0 || span.Status.Description != "" {
			t.Errorf("span %q adopted incoming context or carries events, links or a status description: %+v", span.Name, span)
		}
		for key := range attrMap(span.Attributes) {
			if !allowed[key] {
				t.Errorf("span %q has attribute %q outside the allowlist", span.Name, key)
			}
		}
	}
	if len(r.childSpans()) == 0 {
		t.Errorf("no child span was recorded, so the child span checks proved nothing")
	}
	for _, span := range r.childSpans() {
		if len(span.Attributes) != 0 || len(span.Events) != 0 || len(span.Links) != 0 || span.Status.Description != "" || strings.Contains(span.Name, marker) {
			t.Errorf("child span %q carries attributes, events, links or a status description: %+v", span.Name, span)
		}
		if span.SpanContext.TraceID().String() == incoming {
			t.Errorf("child span %q joined the incoming trace", span.Name)
		}
	}
	collected := r.collect(t)
	for _, name := range []string{metricCalls, metricActive, metricDuration, metricResult, metricText} {
		m, ok := findMetric(collected, name)
		if !ok {
			t.Fatalf("metric %s missing", name)
		}
		var points []attribute.Set
		switch data := m.Data.(type) {
		case metricdata.Sum[int64]:
			for _, p := range data.DataPoints {
				points = append(points, p.Attributes)
			}
		case metricdata.Histogram[int64]:
			for _, p := range data.DataPoints {
				points = append(points, p.Attributes)
			}
		case metricdata.Histogram[float64]:
			for _, p := range data.DataPoints {
				points = append(points, p.Attributes)
			}
		}
		for _, set := range points {
			for key := range attrMap(set.ToSlice()) {
				if !allowed[key] || key == keyError {
					t.Errorf("metric %s has label %q outside the fixed set", name, key)
				}
			}
			if name == metricActive {
				if _, has := set.Value(attribute.Key(keyOutcome)); has {
					t.Errorf("the active counter carries an outcome")
				}
			}
		}
	}
	dump := fmt.Sprintf("%+v %+v %+v", r.callSpans(), r.childSpans(), collected)
	if strings.Contains(dump, marker) {
		t.Errorf("a private marker reached a signal")
	}
}

func TestMalformedMessagesRejectedBeforeDispatchStartNoToolSpan(t *testing.T) {
	r, wire := newRig()
	h := protocolHost(t, true, isolated(t), wire)
	line := h.callMeta("tools/list", `{}`, modernMeta)
	if !gjson.Get(line, "result.tools").Exists() {
		t.Fatalf("tools/list failed: %.200s", line)
	}
	if _, err := h.in.Write([]byte(`{"jsonrpc":"2.0","id":99,"method":"tools/call","params":"not an object"}` + "\n")); err != nil {
		t.Fatal(err)
	}
	// Another valid call proves the server read past the bad line.
	call(t, h, true, "read_workflow", `{}`)
	if spans := r.callSpans(); len(spans) != 1 || spans[0].Name != "tools/call read_workflow" {
		t.Fatalf("spans = %v, want only the read_workflow attempt", spans)
	}
}
