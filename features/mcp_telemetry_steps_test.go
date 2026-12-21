package features

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/cucumber/godog"
	"github.com/tidwall/gjson"
	collectormetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/proto"
)

// otlpCollector is an in-process OTLP/HTTP receiver on a loopback port chosen by
// the operating system. It keeps every byte it is sent.
type otlpCollector struct {
	server *httptest.Server
	stall  chan struct{}

	mu      sync.Mutex
	raw     [][]byte
	traces  []*collectortrace.ExportTraceServiceRequest
	metrics []*collectormetrics.ExportMetricsServiceRequest
}

func newOTLPCollector(stalls bool) *otlpCollector {
	c := &otlpCollector{stall: make(chan struct{})}
	c.server = httptest.NewServer(http.HandlerFunc(c.serve))
	if !stalls {
		close(c.stall)
	}
	return c
}

// release lets a stalled collector answer and stops it.
func (c *otlpCollector) close() {
	select {
	case <-c.stall:
	default:
		close(c.stall)
	}
	c.server.CloseClientConnections()
	c.server.Close()
}

func (c *otlpCollector) serve(rw http.ResponseWriter, r *http.Request) {
	select {
	case <-c.stall:
	case <-r.Context().Done():
		return
	}
	var body io.Reader = r.Body
	if r.Header.Get("Content-Encoding") == "gzip" {
		unzipped, err := gzip.NewReader(r.Body)
		if err != nil {
			http.Error(rw, err.Error(), http.StatusBadRequest)
			return
		}
		body = unzipped
	}
	data, err := io.ReadAll(body)
	if err != nil {
		http.Error(rw, err.Error(), http.StatusBadRequest)
		return
	}
	c.mu.Lock()
	c.raw = append(c.raw, append([]byte(nil), data...))
	c.mu.Unlock()
	var reply proto.Message
	switch r.URL.Path {
	case "/v1/traces":
		request := &collectortrace.ExportTraceServiceRequest{}
		if err := proto.Unmarshal(data, request); err != nil {
			http.Error(rw, err.Error(), http.StatusBadRequest)
			return
		}
		c.mu.Lock()
		c.traces = append(c.traces, request)
		c.mu.Unlock()
		reply = &collectortrace.ExportTraceServiceResponse{}
	case "/v1/metrics":
		request := &collectormetrics.ExportMetricsServiceRequest{}
		if err := proto.Unmarshal(data, request); err != nil {
			http.Error(rw, err.Error(), http.StatusBadRequest)
			return
		}
		c.mu.Lock()
		c.metrics = append(c.metrics, request)
		c.mu.Unlock()
		reply = &collectormetrics.ExportMetricsServiceResponse{}
	default:
		http.NotFound(rw, r)
		return
	}
	encoded, _ := proto.Marshal(reply)
	rw.Header().Set("Content-Type", "application/x-protobuf")
	_, _ = rw.Write(encoded)
}

// toolSpans returns the exported call spans, ordered by start time.
func (c *otlpCollector) toolSpans() []*tracepb.Span {
	c.mu.Lock()
	defer c.mu.Unlock()
	var spans []*tracepb.Span
	for _, request := range c.traces {
		for _, resource := range request.ResourceSpans {
			for _, scope := range resource.ScopeSpans {
				for _, span := range scope.Spans {
					if strings.HasPrefix(span.Name, "tools/call ") {
						spans = append(spans, span)
					}
				}
			}
		}
	}
	sort.SliceStable(spans, func(i, j int) bool { return spans[i].StartTimeUnixNano < spans[j].StartTimeUnixNano })
	return spans
}

func (c *otlpCollector) allSpans() []*tracepb.Span {
	c.mu.Lock()
	defer c.mu.Unlock()
	var spans []*tracepb.Span
	for _, request := range c.traces {
		for _, resource := range request.ResourceSpans {
			for _, scope := range resource.ScopeSpans {
				spans = append(spans, scope.Spans...)
			}
		}
	}
	return spans
}

// lastMetric returns the metric of that name from the newest export that has it.
func (c *otlpCollector) lastMetric(name string) *metricspb.Metric {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := len(c.metrics) - 1; i >= 0; i-- {
		for _, resource := range c.metrics[i].ResourceMetrics {
			for _, scope := range resource.ScopeMetrics {
				for _, m := range scope.Metrics {
					if m.Name == name {
						return m
					}
				}
			}
		}
	}
	return nil
}

func (c *otlpCollector) requestCounts() (traces, metrics int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.traces), len(c.metrics)
}

func attributesOf(kvs []*commonpb.KeyValue) map[string]string {
	out := map[string]string{}
	for _, kv := range kvs {
		out[kv.Key] = kv.Value.GetStringValue()
	}
	return out
}

func registerMCPTelemetrySteps(sc *godog.ScenarioContext, w *world) {
	sc.Step(`^a local OTLP collector is running$`, func() error { return w.startCollector(false) })
	sc.Step(`^a local OTLP collector is running that never answers$`, func() error { return w.startCollector(true) })
	sc.Step(`^the MCP server exports to the collector$`, func() error { return w.exportTo("OTEL_EXPORTER_OTLP_ENDPOINT", "") })
	sc.Step(`^the MCP server exports traces only to the collector$`, func() error { return w.exportTo("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "/v1/traces") })
	sc.Step(`^the MCP server exports metrics only to the collector$`, func() error { return w.exportTo("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT", "/v1/metrics") })
	sc.Step(`^the MCP server exports to an address nobody listens on$`, w.exportToNowhere)
	sc.Step(`^the host calls the tool "([^"]*)" carrying the incoming trace context with the marker "([^"]*)" and the arguments:$`, w.hostCallsToolWithTraceContext)
	sc.Step(`^the collector received traces and metrics$`, func() error { return w.collectorReceived(true, true) })
	sc.Step(`^the collector received traces only$`, func() error { return w.collectorReceived(true, false) })
	sc.Step(`^the collector received metrics only$`, func() error { return w.collectorReceived(false, true) })
	sc.Step(`^the collector received nothing$`, func() error { return w.collectorReceived(false, false) })
	sc.Step(`^the collector holds (\d+) tool traces, each an independent SERVER root$`, w.collectorHoldsIndependentRoots)
	sc.Step(`^the tool traces report the outcomes "([^"]*)"$`, w.toolTracesReportOutcomes)
	sc.Step(`^the tool traces name the tools "([^"]*)"$`, w.toolTracesNameTools)
	sc.Step(`^every failed tool trace has Error status, an empty description and error.type equal to its outcome$`, w.failedTracesAreMarked)
	sc.Step(`^every exported span and metric label is on the allowlist$`, w.signalsAreOnTheAllowlist)
	sc.Step(`^the collector captured none of the markers:$`, w.collectorCapturedNone)
	sc.Step(`^the exported byte counts equal the raw stdio result sizes$`, w.byteCountsEqualStdio)
	sc.Step(`^the exported call counts and units match the tool traces$`, w.callCountsMatchTraces)
	sc.Step(`^stderr holds exactly (\d+) telemetry warnings?$`, w.stderrHoldsWarnings)
	sc.Step(`^the server stops within 20 seconds though the collector never answers$`, w.serverStopsWithinBudget)
}

func (w *world) startCollector(stalls bool) error {
	c := newOTLPCollector(stalls)
	w.collector = c
	w.cleanups = append(w.cleanups, c.close)
	return nil
}

func (w *world) exportTo(env, path string) error {
	if w.collector == nil {
		return errors.New("no collector is running")
	}
	return w.setEnv(env, w.collector.server.URL+path)
}

// exportToNowhere points the exporters at a loopback port that was just closed.
func (w *world) exportToNowhere() error {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	address := listener.Addr().String()
	_ = listener.Close()
	return w.setEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://"+address)
}

func (w *world) hostCallsToolWithTraceContext(name, marker string, arguments *godog.DocString) error {
	session, err := w.session()
	if err != nil {
		return err
	}
	const incoming = "0af7651916cd43dd8448eb211c80319c"
	w.incomingTrace = incoming
	meta := `{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{},` +
		`"traceparent":"00-` + incoming + `-b7ad6b7169203331-01","tracestate":"vendor=` + marker + `","baggage":"k=` + marker + `"}`
	session.nextID++
	id := session.nextID
	session.toolIDs = append(session.toolIDs, id)
	message := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"_meta":%s,"name":%q,"arguments":%s}}`, id, meta, name, arguments.Content)
	if err := session.send(message); err != nil {
		return err
	}
	response, err := session.await(id)
	if err != nil {
		return err
	}
	w.stdout = response
	return nil
}

func (w *world) collectorReceived(traces, metrics bool) error {
	if w.collector == nil {
		return errors.New("no collector is running")
	}
	gotTraces, gotMetrics := w.collector.requestCounts()
	if (gotTraces > 0) != traces || (gotMetrics > 0) != metrics {
		return fmt.Errorf("the collector received %d trace and %d metric exports, want traces=%v metrics=%v\nstderr: %s", gotTraces, gotMetrics, traces, metrics, w.mcpStderr())
	}
	return nil
}

func (w *world) mcpStderr() string {
	if w.mcp == nil {
		return ""
	}
	return w.mcp.stderr.String()
}

func (w *world) collectorHoldsIndependentRoots(want int) error {
	spans := w.collector.toolSpans()
	if len(spans) != want {
		return fmt.Errorf("the collector holds %d tool traces, want %d", len(spans), want)
	}
	seen := map[string]bool{}
	for _, span := range spans {
		trace := fmt.Sprintf("%x", span.TraceId)
		if seen[trace] {
			return fmt.Errorf("two tool spans share the trace %s", trace)
		}
		seen[trace] = true
		if len(span.ParentSpanId) != 0 || len(span.Links) != 0 || len(span.Events) != 0 {
			return fmt.Errorf("span %q is not an independent root: parent %x, %d links, %d events", span.Name, span.ParentSpanId, len(span.Links), len(span.Events))
		}
		if span.Kind != tracepb.Span_SPAN_KIND_SERVER {
			return fmt.Errorf("span %q kind = %v, want SERVER", span.Name, span.Kind)
		}
		if w.incomingTrace != "" && trace == w.incomingTrace {
			return fmt.Errorf("span %q joined the host's incoming trace", span.Name)
		}
		attrs := attributesOf(span.Attributes)
		if attrs["mcp.method.name"] != "tools/call" || !strings.HasSuffix(span.Name, " "+attrs["gen_ai.tool.name"]) || attrs["ssr.mcp.outcome"] == "" {
			return fmt.Errorf("span %q attributes = %v", span.Name, attrs)
		}
	}
	return nil
}

func splitList(list string) []string {
	var items []string
	for _, item := range strings.Split(list, ",") {
		items = append(items, strings.TrimSpace(item))
	}
	return items
}

func (w *world) toolTracesReportOutcomes(list string) error {
	var got []string
	for _, span := range w.collector.toolSpans() {
		got = append(got, attributesOf(span.Attributes)["ssr.mcp.outcome"])
	}
	if want := splitList(list); strings.Join(got, ",") != strings.Join(want, ",") {
		return fmt.Errorf("outcomes = %v, want %v", got, want)
	}
	return nil
}

func (w *world) toolTracesNameTools(list string) error {
	var got []string
	for _, span := range w.collector.toolSpans() {
		got = append(got, attributesOf(span.Attributes)["gen_ai.tool.name"])
	}
	if want := splitList(list); strings.Join(got, ",") != strings.Join(want, ",") {
		return fmt.Errorf("tools = %v, want %v", got, want)
	}
	return nil
}

func (w *world) failedTracesAreMarked() error {
	failed := map[string]bool{"protocol_error": true, "size_error": true, "tool_error": true}
	for _, span := range w.collector.toolSpans() {
		attrs := attributesOf(span.Attributes)
		outcome := attrs["ssr.mcp.outcome"]
		code := span.GetStatus().GetCode()
		if failed[outcome] {
			if code != tracepb.Status_STATUS_CODE_ERROR || span.GetStatus().GetMessage() != "" || attrs["error.type"] != outcome {
				return fmt.Errorf("span %q (%s): status %v %q error.type %q", span.Name, outcome, code, span.GetStatus().GetMessage(), attrs["error.type"])
			}
			continue
		}
		if code == tracepb.Status_STATUS_CODE_ERROR || attrs["error.type"] != "" {
			return fmt.Errorf("span %q (%s) must not be an error", span.Name, outcome)
		}
	}
	return nil
}

func (w *world) signalsAreOnTheAllowlist() error {
	allowed := map[string]bool{"mcp.method.name": true, "gen_ai.tool.name": true, "ssr.mcp.outcome": true, "error.type": true}
	for _, span := range w.collector.allSpans() {
		if len(span.Events) != 0 || len(span.Links) != 0 || span.GetStatus().GetMessage() != "" {
			return fmt.Errorf("span %q carries events, links or a status description", span.Name)
		}
		for key := range attributesOf(span.Attributes) {
			if !allowed[key] {
				return fmt.Errorf("span %q exports the attribute %q", span.Name, key)
			}
		}
	}
	for _, name := range []string{"ssr.mcp.calls", "ssr.mcp.calls.active", "mcp.server.operation.duration", "ssr.mcp.result.size", "ssr.mcp.text.size"} {
		metric := w.collector.lastMetric(name)
		if metric == nil {
			return fmt.Errorf("metric %s was not exported", name)
		}
		for _, labels := range metricLabels(metric) {
			for key := range attributesOf(labels) {
				if !allowed[key] || key == "error.type" {
					return fmt.Errorf("metric %s has the label %q", name, key)
				}
			}
			if name == "ssr.mcp.calls.active" {
				if _, has := attributesOf(labels)["ssr.mcp.outcome"]; has {
					return errors.New("the active counter carries an outcome")
				}
			}
		}
	}
	return nil
}

func metricLabels(m *metricspb.Metric) [][]*commonpb.KeyValue {
	var all [][]*commonpb.KeyValue
	switch data := m.Data.(type) {
	case *metricspb.Metric_Sum:
		for _, p := range data.Sum.DataPoints {
			all = append(all, p.Attributes)
		}
	case *metricspb.Metric_Histogram:
		for _, p := range data.Histogram.DataPoints {
			all = append(all, p.Attributes)
		}
	}
	return all
}

func (w *world) collectorCapturedNone(markers *godog.DocString) error {
	w.collector.mu.Lock()
	defer w.collector.mu.Unlock()
	if len(w.collector.raw) == 0 {
		return errors.New("the collector captured no bytes, so the search proves nothing")
	}
	for _, marker := range strings.Split(strings.TrimSpace(markers.Content), "\n") {
		marker = strings.TrimSpace(marker)
		if marker == "" {
			continue
		}
		for i, body := range w.collector.raw {
			if bytes.Contains(body, []byte(marker)) {
				return fmt.Errorf("export %d contains the private marker %q", i, marker)
			}
		}
	}
	return nil
}

// histogramTotals returns the sample count and the sum of every data point.
func histogramTotals(m *metricspb.Metric) (count uint64, sum float64, err error) {
	data, ok := m.Data.(*metricspb.Metric_Histogram)
	if !ok {
		return 0, 0, fmt.Errorf("metric %s is not a histogram", m.Name)
	}
	for _, p := range data.Histogram.DataPoints {
		count += p.Count
		sum += p.GetSum()
	}
	return count, sum, nil
}

func (w *world) byteCountsEqualStdio() error {
	session, err := w.session()
	if err != nil {
		return err
	}
	isTool := map[int64]bool{}
	for _, id := range session.toolIDs {
		isTool[int64(id)] = true
	}
	var results, texts int
	var resultBytes, textBytes int
	for _, line := range strings.Split(strings.TrimSuffix(session.raw.String(), "\n"), "\n") {
		parsed := gjson.Parse(line)
		if !parsed.Get("id").Exists() || parsed.Get("method").Exists() || !isTool[parsed.Get("id").Int()] {
			continue
		}
		result := parsed.Get("result")
		if !result.Exists() {
			continue
		}
		results++
		resultBytes += len(result.Raw)
		if block := result.Get("content.0"); block.Get("type").String() == "text" {
			texts++
			textBytes += len(block.Get("text").String())
		}
	}
	if results == 0 {
		return errors.New("the host read no tool result, so the comparison proves nothing")
	}
	for _, check := range []struct {
		name         string
		count, bytes int
	}{{"ssr.mcp.result.size", results, resultBytes}, {"ssr.mcp.text.size", texts, textBytes}} {
		metric := w.collector.lastMetric(check.name)
		if metric == nil {
			return fmt.Errorf("metric %s was not exported", check.name)
		}
		count, sum, err := histogramTotals(metric)
		if err != nil {
			return err
		}
		if int(count) != check.count || int(sum) != check.bytes {
			return fmt.Errorf("%s = %d samples, %v bytes; the raw stdio has %d results of %d bytes", check.name, count, sum, check.count, check.bytes)
		}
	}
	return nil
}

func (w *world) callCountsMatchTraces() error {
	spans := w.collector.toolSpans()
	byOutcome := map[string]int64{}
	for _, span := range spans {
		byOutcome[attributesOf(span.Attributes)["ssr.mcp.outcome"]]++
	}
	calls := w.collector.lastMetric("ssr.mcp.calls")
	if calls == nil {
		return errors.New("ssr.mcp.calls was not exported")
	}
	if calls.Unit != "{call}" {
		return fmt.Errorf("ssr.mcp.calls unit = %q", calls.Unit)
	}
	got := map[string]int64{}
	for _, p := range calls.GetSum().DataPoints {
		got[attributesOf(p.Attributes)["ssr.mcp.outcome"]] += p.GetAsInt()
	}
	if fmt.Sprint(got) != fmt.Sprint(byOutcome) {
		return fmt.Errorf("completed calls by outcome = %v, the traces say %v", got, byOutcome)
	}
	active := w.collector.lastMetric("ssr.mcp.calls.active")
	if active == nil || active.Unit != "{call}" {
		return errors.New("ssr.mcp.calls.active is missing or has the wrong unit")
	}
	for _, p := range active.GetSum().DataPoints {
		if p.GetAsInt() != 0 {
			return fmt.Errorf("active calls = %d at exit, want 0", p.GetAsInt())
		}
	}
	duration := w.collector.lastMetric("mcp.server.operation.duration")
	if duration == nil || duration.Unit != "s" {
		return errors.New("mcp.server.operation.duration is missing or has the wrong unit")
	}
	if count, _, err := histogramTotals(duration); err != nil || int(count) != len(spans) {
		return fmt.Errorf("duration samples = %d (%v), want %d", count, err, len(spans))
	}
	for _, name := range []string{"ssr.mcp.result.size", "ssr.mcp.text.size"} {
		if m := w.collector.lastMetric(name); m == nil || m.Unit != "By" {
			return fmt.Errorf("%s is missing or has the wrong unit", name)
		}
	}
	return nil
}

func (w *world) stderrHoldsWarnings(want int) error {
	session, err := w.session()
	if err != nil {
		return err
	}
	got := strings.Count(session.stderr.String(), "warning: telemetry")
	if got != want {
		return fmt.Errorf("stderr holds %d telemetry warnings, want %d:\n%s", got, want, session.stderr.String())
	}
	return nil
}

// serverStopsWithinBudget closes stdin and requires the process to end soon
// after the five-second shutdown budget, though the collector never answers.
func (w *world) serverStopsWithinBudget() error {
	session, err := w.session()
	if err != nil {
		return err
	}
	_ = session.stdin.Close()
	select {
	case <-session.exited:
	case <-time.After(20 * time.Second):
		_ = session.cmd.Process.Kill()
		return errors.New("the server did not stop within 20 seconds of a stalled collector")
	}
	if session.exitErr != nil {
		return fmt.Errorf("the server exited with %v\nstderr: %s", session.exitErr, session.stderr.String())
	}
	return nil
}
