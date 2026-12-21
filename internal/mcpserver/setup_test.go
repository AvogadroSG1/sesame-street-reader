package mcpserver_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
)

// The host _meta of a 2026-07-28 host that can show a form, and of one that
// cannot show any prompt.
const (
	promptMeta   = `{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{"elicitation":{"form":{}}}}`
	noPromptMeta = modernMeta
)

const setupDocument = "# Title\n\nThe reviewer reads every sentence carefully. Short one.\n"

// controlledInstaller stands in for the detached `sidecar install`. It claims
// the root with the real lock and state, holds until released, and then ends
// the run the way an installer would. It never runs uv and never touches the
// network. Every Launch is counted.
type controlledInstaller struct {
	calls   atomic.Int32
	release chan struct{}
	// fail, when set, ends the run with this error instead of success.
	fail error
	// installs creates the managed interpreter on success.
	installs bool
	mu       sync.Mutex
	specs    []sidecarsetup.Spec
	done     sync.WaitGroup
}

func newInstaller() *controlledInstaller {
	return &controlledInstaller{release: make(chan struct{}), installs: true}
}

func (c *controlledInstaller) Launch(_ context.Context, spec sidecarsetup.Spec) error {
	c.calls.Add(1)
	c.mu.Lock()
	c.specs = append(c.specs, spec)
	c.mu.Unlock()
	c.done.Add(1)
	go func() {
		defer c.done.Done()
		run, err := sidecarsetup.BeginWithin(spec.Root, 10*time.Second)
		if err != nil {
			return
		}
		run.Stage("downloading models")
		<-c.release
		if c.fail != nil {
			run.Finish(c.fail)
			return
		}
		if c.installs {
			writeInterpreter(spec.Root)
		}
		run.Finish(nil)
	}()
	return nil
}

// finish releases the installer and waits for it to end.
func (c *controlledInstaller) finish(t *testing.T) {
	t.Helper()
	select {
	case <-c.release:
	default:
		close(c.release)
	}
	c.done.Wait()
}

func writeInterpreter(root string) {
	python := syntaxsidecar.VenvPythonFor(syntaxsidecar.GOOS, filepath.Join(root, "sidecar", ".venv"))
	_ = os.MkdirAll(filepath.Dir(python), 0o755)
	_ = os.WriteFile(python, nil, 0o755)
}

// setupVars isolates the settings and the Sidecar root under a temporary
// directory and leaves no interpreter override. It returns the variables and the
// Sidecar root they select.
func setupVars(t *testing.T, mode string) (map[string]string, string) {
	t.Helper()
	home := t.TempDir()
	data := filepath.Join(home, "data")
	vars := map[string]string{
		"HOME": home, "USERPROFILE": home, "XDG_CONFIG_HOME": filepath.Join(home, "config"),
		"AppData": filepath.Join(home, "appdata"), "LocalAppData": filepath.Join(home, "localappdata"),
		"XDG_DATA_HOME": data,
	}
	if mode != "" {
		vars[mcpserver.InstallModeEnv] = mode
	}
	return vars, filepath.Join(data, "sesame-street-reader")
}

// modelClient is a fake Sidecar that reports fixed capabilities.
type modelClient struct {
	caps     sidecar.Capabilities
	parseErr error
}

var bothModels = sidecar.Capabilities{
	Spacy:  sidecar.ModelCapability{Available: true, Model: "en_core_web_trf"},
	Gliner: sidecar.ModelCapability{Available: true, Model: "gliner"},
}

func (m *modelClient) ParseWithSpans(_ context.Context, sentences []string, _, _ [][]sidecar.Span) ([]sidecar.Result, error) {
	if m.parseErr != nil {
		return nil, m.parseErr
	}
	out := make([]sidecar.Result, len(sentences))
	for i, sentence := range sentences {
		out[i] = sidecar.Result{TUnits: []sidecar.TUnit{{Clauses: 1, Start: 0, End: len([]rune(sentence))}}}
	}
	return out, nil
}
func (m *modelClient) Capabilities() sidecar.Capabilities { return m.caps }
func (m *modelClient) Close() error                       { return nil }

// privateModels is a fake Sidecar subprocess owned by the server. A server keeps
// one between measurements, which is the only worker it may use during setup.
type privateModels struct{ *modelClient }

func (privateModels) Private() bool { return true }

func connectPrivateModels(c *modelClient) func(context.Context, sidecar.Config) (syntaxsidecar.Client, error) {
	return func(context.Context, sidecar.Config) (syntaxsidecar.Client, error) { return privateModels{c}, nil }
}

func connectModels(c *modelClient) func(context.Context, sidecar.Config) (syntaxsidecar.Client, error) {
	return func(context.Context, sidecar.Config) (syntaxsidecar.Client, error) { return c, nil }
}

// setupHost starts a server with the controlled installer. exe is the running
// executable the installer would be started from.
func setupHost(t *testing.T, vars map[string]string, installer *controlledInstaller, tune func(*mcpserver.Config)) *host {
	t.Helper()
	return startHost(t, t.TempDir(), vars, func(cfg *mcpserver.Config) {
		cfg.Launch = installer.Launch
		cfg.Executable = filepath.Join(t.TempDir(), "sesame-street-reader")
		if tune != nil {
			tune(cfg)
		}
	})
}

// measureCall is one tools/call of a measurement tool.
type measureCall struct {
	tool string
}

func (m measureCall) params(extra string) string {
	args := fmt.Sprintf(`{"text":%q}`, setupDocument)
	if m.tool == "measure_sections" {
		args = fmt.Sprintf(`{"text":%q,"sections":[0]}`, setupDocument)
	}
	return fmt.Sprintf(`{"name":%q,"arguments":%s%s}`, m.tool, args, extra)
}

// retry answers the prompt of an earlier response. state is the requestState to
// echo.
func (m measureCall) retry(state, action string, install bool) string {
	content := ""
	if action == "accept" {
		content = fmt.Sprintf(`,"content":{"install":%v}`, install)
	}
	return m.params(fmt.Sprintf(`,"requestState":%q,"inputResponses":{"model_setup":{"action":%q%s}}`, state, action, content))
}

// requirePrompt checks that the response asks for approval and returns its
// requestState.
func requirePrompt(t *testing.T, response string) string {
	t.Helper()
	request := gjson.Get(response, "result.inputRequests.model_setup")
	if !request.Exists() || gjson.Get(response, "result.resultType").String() != "input_required" {
		t.Fatalf("want an input-required result, got %s", response)
	}
	// The SDK writes the absent content as null. Anything else is a result that
	// also carries a measurement, which the protocol forbids.
	if content := gjson.Get(response, "result.content"); (content.Exists() && content.Type != gjson.Null) || gjson.Get(response, "result.structuredContent").Exists() {
		t.Fatalf("an input-required result must carry no content: %s", response)
	}
	state := gjson.Get(response, "result.requestState").String()
	if state == "" {
		t.Fatalf("the prompt carries no requestState: %s", response)
	}
	return state
}

func requireNoPrompt(t *testing.T, response string) {
	t.Helper()
	if gjson.Get(response, "result.inputRequests").Exists() || gjson.Get(response, "result.requestState").Exists() {
		t.Fatalf("no prompt was expected: %s", response)
	}
}

func setupOf(t *testing.T, response string) gjson.Result {
	t.Helper()
	setup := gjson.Get(response, "result.structuredContent.setup")
	if !setup.Exists() || gjson.Get(response, "result.isError").Bool() {
		t.Fatalf("want a measurement with a setup block, got %s", response)
	}
	return setup
}

func requireStage(t *testing.T, response, stage string) gjson.Result {
	t.Helper()
	setup := setupOf(t, response)
	if got := setup.Get("stage").String(); got != stage {
		t.Fatalf("stage = %q, want %q:\n%s", got, stage, setup.Raw)
	}
	return setup
}

// Every cell is written out by hand from decision 10's consent table and its
// ask-mode exchange. A host with no prompt capability and a host with form
// elicitation each answer in five ways.
func TestModelSetupByModeHostAndAnswer(t *testing.T) {
	type result struct {
		installs int
		stage    string
		// prompted: the first response asks for approval.
		prompted bool
		// asksAgain: after the answer the server prompts again instead of
		// returning a measurement.
		asksAgain bool
		// quiet: a later call prompts no more.
		quiet bool
	}
	const (
		none       = "no retry"
		approve    = "matching approval"
		decline    = "decline"
		cancel     = "cancel"
		mismatched = "mismatched retry"
	)
	for _, tc := range []struct {
		mode, host, answer string
		want               result
	}{
		// never: nothing prompts and nothing installs.
		{"never", "prompt", none, result{0, "not_installed", false, false, true}},
		{"never", "prompt", approve, result{0, "not_installed", false, false, true}},
		{"never", "no prompt", none, result{0, "not_installed", false, false, true}},
		// always: it starts with no question, on either host.
		{"always", "prompt", none, result{1, "installing", false, false, true}},
		{"always", "no prompt", none, result{1, "installing", false, false, true}},
		// ask on a host with no prompt: nothing starts, whatever the retry says.
		{"ask", "no prompt", none, result{0, "not_installed", false, false, true}},
		{"ask", "no prompt", approve, result{0, "not_installed", false, false, true}},
		// ask on a host that can prompt.
		{"ask", "prompt", none, result{0, "", true, false, false}},
		{"ask", "prompt", approve, result{1, "installing", true, false, true}},
		{"ask", "prompt", decline, result{0, "not_installed", true, false, true}},
		{"ask", "prompt", cancel, result{0, "not_installed", true, false, true}},
		{"ask", "prompt", mismatched, result{0, "", true, true, false}},
		// unset selects ask.
		{"", "prompt", approve, result{1, "installing", true, false, true}},
		{"", "no prompt", none, result{0, "not_installed", false, false, true}},
	} {
		for _, tool := range []string{"measure_document", "measure_sections"} {
			name := fmt.Sprintf("%s/%s/%s/%s", firstNonEmpty(tc.mode, "unset"), tc.host, tc.answer, tool)
			t.Run(name, func(t *testing.T) {
				vars, _ := setupVars(t, tc.mode)
				installer := newInstaller()
				t.Cleanup(func() { installer.finish(t) })
				h := setupHost(t, vars, installer, nil)
				meta := noPromptMeta
				if tc.host == "prompt" {
					meta = promptMeta
				}
				call := measureCall{tool}
				h.callMeta("server/discover", `{}`, meta)

				first := h.callMeta("tools/call", call.params(""), meta)
				var last string
				if tc.want.prompted {
					state := requirePrompt(t, first)
					switch tc.answer {
					case approve:
						last = h.callMeta("tools/call", call.retry(state, "accept", true), meta)
					case decline:
						last = h.callMeta("tools/call", call.retry(state, "decline", false), meta)
					case cancel:
						last = h.callMeta("tools/call", call.retry(state, "cancel", false), meta)
					case mismatched:
						last = h.callMeta("tools/call", call.retry("model-setup:not-issued-by-this-server", "accept", true), meta)
					default:
						last = first
					}
				} else {
					requireNoPrompt(t, first)
					last = first
					if tc.answer == approve {
						// A retry nobody asked for grants nothing.
						last = h.callMeta("tools/call", call.retry("model-setup:forged", "accept", true), meta)
					}
				}
				if got := int(installer.calls.Load()); got != tc.want.installs {
					t.Fatalf("installer launches = %d, want %d", got, tc.want.installs)
				}
				if tc.want.asksAgain {
					requirePrompt(t, last)
				} else if tc.want.stage != "" {
					requireNoPrompt(t, last)
					setup := requireStage(t, last, tc.want.stage)
					if tc.want.stage == "not_installed" && !strings.Contains(setup.Get("repair_command").String(), "sidecar install --dir") {
						t.Errorf("a skipped setup must supply the repair command: %s", setup.Raw)
					}
					if tc.want.installs == 1 && setup.Get("repair_command").Exists() {
						t.Errorf("a running install needs no repair command: %s", setup.Raw)
					}
					// Every Go metric is there, and the models say why they are gone.
					doc := gjson.Get(last, "result.structuredContent")
					if tool == "measure_document" && !doc.Get("document.mtld").Exists() {
						t.Errorf("the Go metrics are missing: %s", last)
					}
					if setup.Get("models.spacy.available").Bool() || setup.Get("models.spacy.reason").String() == "" {
						t.Errorf("models.spacy = %s, want unavailable with a reason", setup.Get("models.spacy").Raw)
					}
				}
				if tc.want.quiet {
					again := h.callMeta("tools/call", call.params(""), meta)
					requireNoPrompt(t, again)
					if got := int(installer.calls.Load()); got != tc.want.installs {
						t.Fatalf("a later call changed the launches to %d, want %d", got, tc.want.installs)
					}
				}
			})
		}
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// The consent question: one boolean in a form, with the warning decision 10
// requires and the root the files go to.
func TestTheApprovalFormWarnsAboutTheDownload(t *testing.T) {
	vars, root := setupVars(t, "ask")
	installer := newInstaller()
	t.Cleanup(func() { installer.finish(t) })
	h := setupHost(t, vars, installer, nil)
	h.callMeta("server/discover", `{}`, promptMeta)
	response := h.callMeta("tools/call", measureCall{"measure_document"}.params(""), promptMeta)
	requirePrompt(t, response)
	request := gjson.Get(response, "result.inputRequests.model_setup")
	if request.Get("method").String() != "elicitation/create" || request.Get("params.mode").String() != "form" {
		t.Fatalf("the request is not a form elicitation: %s", request.Raw)
	}
	message := request.Get("params.message").String()
	for _, want := range []string{"downloads several GB", "writes local files", "continues in the background after the host exits", "one install attempt", root} {
		if !strings.Contains(message, want) {
			t.Errorf("the message %q does not contain %q", message, want)
		}
	}
	schema := request.Get("params.requestedSchema")
	if schema.Get("type").String() != "object" || schema.Get("properties.install.type").String() != "boolean" || schema.Get("required.0").String() != "install" {
		t.Errorf("the schema is not one boolean named install: %s", schema.Raw)
	}
	if schema.Get("properties.install.default").Bool() {
		t.Errorf("the form must not default to approval: %s", schema.Raw)
	}
	if installer.calls.Load() != 0 {
		t.Error("asking must not start setup")
	}
}

// A retry for another request does not approve this one: the state binds the
// tool and the arguments.
func TestAnApprovalForAnotherRequestGrantsNothing(t *testing.T) {
	vars, _ := setupVars(t, "ask")
	installer := newInstaller()
	t.Cleanup(func() { installer.finish(t) })
	h := setupHost(t, vars, installer, nil)
	h.callMeta("server/discover", `{}`, promptMeta)
	state := requirePrompt(t, h.callMeta("tools/call", measureCall{"measure_document"}.params(""), promptMeta))
	// The same state on the other tool.
	response := h.callMeta("tools/call", measureCall{"measure_sections"}.retry(state, "accept", true), promptMeta)
	requirePrompt(t, response)
	// The same state with other arguments.
	other := fmt.Sprintf(`{"name":"measure_document","arguments":{"text":"# Other\n\nA different document.\n"},"requestState":%q,"inputResponses":{"model_setup":{"action":"accept","content":{"install":true}}}}`, state)
	requirePrompt(t, h.callMeta("tools/call", other, promptMeta))
	// An accept that leaves the box unticked is a refusal.
	response = h.callMeta("tools/call", measureCall{"measure_document"}.retry(state, "accept", false), promptMeta)
	requireStage(t, response, "not_installed")
	if installer.calls.Load() != 0 {
		t.Errorf("launches = %d, want 0", installer.calls.Load())
	}
}

// The legacy path: the SDK asks the host with elicitation/create over stdio and
// the handler runs again with the answer. The host here answers on the wire.
func TestLegacyHostAnswersTheElicitationRequestOverStdio(t *testing.T) {
	for _, tc := range []struct {
		action   string
		content  string
		installs int
		stage    string
	}{
		{"accept", `{"install":true}`, 1, "installing"},
		{"accept", `{"install":false}`, 0, "not_installed"},
		{"decline", ``, 0, "not_installed"},
		{"cancel", ``, 0, "not_installed"},
	} {
		t.Run(tc.action+tc.content, func(t *testing.T) {
			vars, _ := setupVars(t, "ask")
			installer := newInstaller()
			t.Cleanup(func() { installer.finish(t) })
			h := setupHost(t, vars, installer, nil)
			h.call("initialize", `{"protocolVersion":"2025-06-18","capabilities":{"elicitation":{}},"clientInfo":{"name":"t","version":"1"}}`, false)
			if _, err := io.WriteString(h.in, `{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n"); err != nil {
				t.Fatal(err)
			}
			var asked []string
			response := h.callAnswering("tools/call", measureCall{"measure_document"}.params(""), func(request string) string {
				asked = append(asked, request)
				if tc.content == "" {
					return fmt.Sprintf(`{"action":%q}`, tc.action)
				}
				return fmt.Sprintf(`{"action":%q,"content":%s}`, tc.action, tc.content)
			})
			if len(asked) != 1 || gjson.Get(asked[0], "method").String() != "elicitation/create" || gjson.Get(asked[0], "params.mode").String() != "form" {
				t.Fatalf("the server must send one form elicitation request, sent %v", asked)
			}
			requireStage(t, response, tc.stage)
			if got := int(installer.calls.Load()); got != tc.installs {
				t.Fatalf("launches = %d, want %d", got, tc.installs)
			}
			// A decline or cancel suppresses the question for the session.
			again := h.callAnswering("tools/call", measureCall{"measure_document"}.params(""), func(request string) string {
				if tc.installs == 0 {
					t.Errorf("the server asked again after a refusal: %s", request)
				}
				return `{"action":"decline"}`
			})
			setupOf(t, again)
		})
	}
}

// callAnswering sends a request and answers any server-to-client
// elicitation/create request that arrives before the response.
func (h *host) callAnswering(method, params string, answer func(request string) string) string {
	h.t.Helper()
	h.nextID++
	line := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":%q,"params":%s}`, h.nextID, method, params)
	if _, err := io.WriteString(h.in, line+"\n"); err != nil {
		h.t.Fatal(err)
	}
	for {
		select {
		case got, ok := <-h.lines:
			if !ok {
				h.t.Fatalf("server closed stdout before answering %s", method)
			}
			if gjson.Get(got, "method").String() == "elicitation/create" {
				reply := fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":%s}`, gjson.Get(got, "id").Raw, answer(got))
				if _, err := io.WriteString(h.in, reply+"\n"); err != nil {
					h.t.Fatal(err)
				}
				continue
			}
			if gjson.Get(got, "id").Int() == int64(h.nextID) && !gjson.Get(got, "method").Exists() {
				return got
			}
		case <-time.After(60 * time.Second):
			h.t.Fatalf("no answer to %s", method)
		}
	}
}

// An inference failure with every model file present never starts setup, even
// in always. A broken interpreter override never starts it either, and the result
// explains the fix instead of offering a managed install command.
func TestNeitherAnInferenceFailureNorABrokenOverrideStartsSetup(t *testing.T) {
	t.Run("inference failure with the files present", func(t *testing.T) {
		for _, mode := range []string{"always", "ask", "never"} {
			t.Run(mode, func(t *testing.T) {
				vars, root := setupVars(t, mode)
				writeInterpreter(root)
				installer := newInstaller()
				t.Cleanup(func() { installer.finish(t) })
				client := &modelClient{caps: bothModels, parseErr: errors.New("the sidecar crashed mid-batch")}
				h := setupHost(t, vars, installer, func(cfg *mcpserver.Config) { cfg.Connect = connectModels(client) })
				h.callMeta("server/discover", `{}`, promptMeta)
				response := h.callMeta("tools/call", measureCall{"measure_document"}.params(""), promptMeta)
				requireNoPrompt(t, response)
				setup := requireStage(t, response, "ready")
				if setup.Get("repair_command").Exists() {
					t.Errorf("an inference failure needs no install command: %s", setup.Raw)
				}
				if got := gjson.Get(response, "result.structuredContent.document.mean_t_unit_length.status").String(); got != "unavailable" {
					t.Errorf("the syntax metric is %q, want unavailable", got)
				}
				if installer.calls.Load() != 0 {
					t.Fatalf("an inference failure started setup %d times", installer.calls.Load())
				}
			})
		}
	})
	t.Run("a model that fails while it runs", func(t *testing.T) {
		for _, mode := range []string{"always", "ask"} {
			t.Run(mode, func(t *testing.T) {
				vars, root := setupVars(t, mode)
				writeInterpreter(root)
				installer := newInstaller()
				t.Cleanup(func() { installer.finish(t) })
				client := &modelClient{caps: sidecar.Capabilities{
					Spacy:  sidecar.ModelCapability{Available: true, Model: "en_core_web_trf"},
					Gliner: sidecar.ModelCapability{Available: false, Reason: "GLiNER ran out of memory on this batch"},
				}}
				h := setupHost(t, vars, installer, func(cfg *mcpserver.Config) { cfg.Connect = connectModels(client) })
				h.callMeta("server/discover", `{}`, promptMeta)
				response := h.callMeta("tools/call", measureCall{"measure_document"}.params(""), promptMeta)
				requireNoPrompt(t, response)
				setup := requireStage(t, response, "ready")
				if setup.Get("models.gliner.reason").String() != "GLiNER ran out of memory on this batch" || setup.Get("repair_command").Exists() {
					t.Errorf("the gap keeps its own reason and offers no install: %s", setup.Raw)
				}
				if installer.calls.Load() != 0 {
					t.Fatalf("a model that fails while running started setup %d times", installer.calls.Load())
				}
			})
		}
	})
	t.Run("broken override", func(t *testing.T) {
		for _, mode := range []string{"always", "ask", "never"} {
			t.Run(mode, func(t *testing.T) {
				vars, _ := setupVars(t, mode)
				broken := filepath.Join(t.TempDir(), "no", "python")
				vars[syntaxsidecar.PythonEnv] = broken
				installer := newInstaller()
				t.Cleanup(func() { installer.finish(t) })
				h := setupHost(t, vars, installer, nil)
				h.callMeta("server/discover", `{}`, promptMeta)
				response := h.callMeta("tools/call", measureCall{"measure_document"}.params(""), promptMeta)
				requireNoPrompt(t, response)
				setup := requireStage(t, response, "override")
				reason := setup.Get("reason").String()
				if !strings.Contains(reason, "SESAME_SIDECAR_PYTHON") || !strings.Contains(reason, broken) {
					t.Errorf("the reason must name the override: %q", reason)
				}
				if !strings.Contains(setup.Get("next_step").String(), "unset it") {
					t.Errorf("the next step must explain the fix: %q", setup.Get("next_step").String())
				}
				if setup.Get("repair_command").Exists() || strings.Contains(setup.Raw, "sidecar install --dir") {
					t.Errorf("a broken override must not suggest a managed install: %s", setup.Raw)
				}
				if installer.calls.Load() != 0 {
					t.Fatalf("a broken override started setup %d times", installer.calls.Load())
				}
			})
		}
	})
}

// While setup runs, a measurement returns every Go metric and the model results
// that work. The Sidecar here has spaCy and lacks GLiNER's weights. The first
// call starts the private child before setup is live; the later calls may use
// only that idle child, since nothing may start Python while setup owns the root.
func TestResultsDuringSetupKeepGoMetricsAndWorkingModels(t *testing.T) {
	vars, root := setupVars(t, "always")
	writeInterpreter(root)
	installer := newInstaller()
	t.Cleanup(func() { installer.finish(t) })
	client := &modelClient{caps: sidecar.Capabilities{
		Spacy:  sidecar.ModelCapability{Available: true, Model: "en_core_web_trf"},
		Gliner: sidecar.ModelCapability{Available: false, Reason: "could not load pinned GLiNER model: weights are absent; run sesame-street-reader sidecar install to pre-fetch it"},
	}}
	h := setupHost(t, vars, installer, func(cfg *mcpserver.Config) { cfg.Connect = connectPrivateModels(client) })
	h.callMeta("server/discover", `{}`, noPromptMeta)
	for _, tool := range []string{"measure_document", "measure_sections"} {
		response := h.callMeta("tools/call", measureCall{tool}.params(""), noPromptMeta)
		setup := requireStage(t, response, "installing")
		if setup.Get("detail").String() == "" {
			t.Errorf("an install in progress names its step: %s", setup.Raw)
		}
		if !setup.Get("models.spacy.available").Bool() || setup.Get("models.gliner.available").Bool() || !strings.Contains(setup.Get("models.gliner.reason").String(), "GLiNER") {
			t.Errorf("%s: models = %s, want spaCy available and GLiNER missing with its reason", tool, setup.Get("models").Raw)
		}
		if tool != "measure_document" {
			continue
		}
		document := gjson.Get(response, "result.structuredContent.document")
		for _, key := range []string{"mean_sentence_length", "max_sentence_length", "paragraph_length", "mtld", "nominalization_density", "prose_comparison", "diagrams", "tables"} {
			if !document.Get(key).Exists() {
				t.Errorf("the Go metric %s is missing", key)
			}
		}
		if got := document.Get("mean_t_unit_length.status").String(); got != "ok" {
			t.Errorf("the spaCy metric mean_t_unit_length is %q, want ok", got)
		}
		if got := document.Get("entity_layer_churn.status").String(); got != "unavailable" {
			t.Errorf("the GLiNER metric entity_layer_churn is %q, want unavailable", got)
		}
	}
	if installer.calls.Load() != 1 {
		t.Fatalf("launches = %d, want 1: the second call found the install live", installer.calls.Load())
	}
}

// Concurrent calls in one server, and a second server sharing the root, start at
// most one install between them. The lock and the state are the real ones; only
// the installer is controlled.
func TestConcurrentCallsAndServersAtOneRootStartOneInstall(t *testing.T) {
	vars, root := setupVars(t, "always")
	installer := newInstaller()
	t.Cleanup(func() { installer.finish(t) })
	var sessions []*mcp.ClientSession
	for i := 0; i < 2; i++ {
		server := mcpserver.New(mcpserver.Config{
			Version: "test", Env: hostenv.New(t.TempDir(), vars), StartDir: t.TempDir(),
			Launch: installer.Launch, Executable: filepath.Join(t.TempDir(), "ssr"),
		})
		t.Cleanup(server.Close)
		serverEnd, clientEnd := mcp.NewInMemoryTransports()
		ctx, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel)
		serverSession, err := server.MCP().Connect(ctx, serverEnd, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = serverSession.Close() })
		session, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "1"}, nil).Connect(ctx, clientEnd, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = session.Close() })
		sessions = append(sessions, session)
	}
	var wg sync.WaitGroup
	stages := make(chan string, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tool := "measure_document"
			if i%2 == 1 {
				tool = "measure_sections"
			}
			args := map[string]any{"text": setupDocument}
			if tool == "measure_sections" {
				args["sections"] = []int{0}
			}
			res, err := sessions[i%2].CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
			if err != nil {
				t.Error(err)
				return
			}
			raw, _ := json.Marshal(res.StructuredContent)
			stages <- gjson.GetBytes(raw, "setup.stage").String()
		}()
	}
	wg.Wait()
	close(stages)
	for stage := range stages {
		if stage != "installing" {
			t.Errorf("stage = %q, want installing for every call", stage)
		}
	}
	if got := installer.calls.Load(); got != 1 {
		t.Fatalf("launches = %d across 16 calls and 2 servers, want 1", got)
	}
	snap, _ := sidecarsetup.Status(root)
	if !snap.Live {
		t.Errorf("the install is not live: %+v", snap)
	}
}

// A failed install yields the repair command, and a second server at the same
// root, started later, reads the failure from the persistent state: even always
// waits for the manual repair.
func TestFailedSetupBlocksRetriesAcrossRestartsAndSuppliesTheRepairCommand(t *testing.T) {
	vars, root := setupVars(t, "always")
	installer := newInstaller()
	installer.fail = errors.New("uv is not on PATH")
	h := setupHost(t, vars, installer, nil)
	h.callMeta("server/discover", `{}`, noPromptMeta)
	first := h.callMeta("tools/call", measureCall{"measure_document"}.params(""), noPromptMeta)
	requireStage(t, first, "installing")
	installer.finish(t)

	for restart := 0; restart < 2; restart++ {
		next := setupHost(t, vars, installer, nil)
		next.callMeta("server/discover", `{}`, noPromptMeta)
		response := next.callMeta("tools/call", measureCall{"measure_document"}.params(""), noPromptMeta)
		setup := requireStage(t, response, "failed")
		if !strings.Contains(setup.Get("reason").String(), "uv is not on PATH") {
			t.Errorf("the reason must carry the cause: %q", setup.Get("reason").String())
		}
		if !strings.Contains(setup.Get("repair_command").String(), "sidecar install --dir") || !strings.Contains(setup.Get("repair_command").String(), root) {
			t.Errorf("repair_command = %q, want the install command for %s", setup.Get("repair_command").String(), root)
		}
		if got := gjson.Get(response, "result.structuredContent.document.mtld").Exists(); !got {
			t.Error("a failed setup still returns the Go metrics")
		}
	}
	if installer.calls.Load() != 1 {
		t.Fatalf("launches = %d, want 1: a failure blocks automatic retries even in always", installer.calls.Load())
	}
}

// An interrupted installer blocks retries too.
func TestInterruptedSetupBlocksAutomaticRetries(t *testing.T) {
	vars, _ := setupVars(t, "always")
	installer := newInstaller()
	t.Cleanup(func() { installer.finish(t) })
	// The launcher claims nothing, as an installer that died before it began.
	dead := func(context.Context, sidecarsetup.Spec) error { installer.calls.Add(1); return nil }
	h := setupHost(t, vars, installer, func(cfg *mcpserver.Config) { cfg.Launch = dead })
	h.callMeta("server/discover", `{}`, noPromptMeta)
	requireStage(t, h.callMeta("tools/call", measureCall{"measure_document"}.params(""), noPromptMeta), "installing")

	later := time.Now().Add(sidecarsetup.StartGrace + time.Minute)
	t.Cleanup(sidecarsetup.SetClockForTest(func() time.Time { return later }))
	response := h.callMeta("tools/call", measureCall{"measure_document"}.params(""), noPromptMeta)
	setup := requireStage(t, response, "interrupted")
	if !strings.Contains(setup.Get("reason").String(), "interrupted") || !strings.Contains(setup.Get("repair_command").String(), "sidecar install --dir") {
		t.Errorf("an interrupted install reports itself and the repair command: %s", setup.Raw)
	}
	if installer.calls.Load() != 1 {
		t.Fatalf("launches = %d, want 1", installer.calls.Load())
	}
}

// After a repair, the next call returns every model working, with no restart.
// A manual `sidecar install` publishes through the shared state; a repair that
// bypassed it is noticed when the models answer.
func TestALaterCallDetectsRecoveryWithoutARestart(t *testing.T) {
	for _, tc := range []struct {
		name   string
		repair func(t *testing.T, root string)
	}{
		{"manual sidecar install", func(t *testing.T, root string) {
			run, err := sidecarsetup.Begin(root)
			if err != nil {
				t.Fatal(err)
			}
			writeInterpreter(root)
			run.Finish(nil)
		}},
		{"repair outside the install state", func(_ *testing.T, root string) { writeInterpreter(root) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			vars, root := setupVars(t, "always")
			installer := newInstaller()
			installer.fail = errors.New("network down")
			client := &modelClient{caps: bothModels}
			h := setupHost(t, vars, installer, func(cfg *mcpserver.Config) { cfg.Connect = connectModels(client) })
			h.callMeta("server/discover", `{}`, noPromptMeta)
			requireStage(t, h.callMeta("tools/call", measureCall{"measure_document"}.params(""), noPromptMeta), "installing")
			installer.finish(t)
			requireStage(t, h.callMeta("tools/call", measureCall{"measure_document"}.params(""), noPromptMeta), "failed")

			tc.repair(t, root)
			response := h.callMeta("tools/call", measureCall{"measure_document"}.params(""), noPromptMeta)
			setup := requireStage(t, response, "ready")
			if !setup.Get("models.spacy.available").Bool() || !setup.Get("models.gliner.available").Bool() {
				t.Errorf("both models must be available after the repair: %s", setup.Raw)
			}
			if setup.Get("reason").Exists() || setup.Get("repair_command").Exists() {
				t.Errorf("a repaired Sidecar reports no failure: %s", setup.Raw)
			}
			if got := gjson.Get(response, "result.structuredContent.document.entity_layer_churn.status").String(); got != "ok" {
				t.Errorf("entity_layer_churn = %q, want ok", got)
			}
			if snap, _ := sidecarsetup.Status(root); snap.Outcome != sidecarsetup.OutcomeReady {
				t.Errorf("the install state is %+v, want ready", snap)
			}
			if installer.calls.Load() != 1 {
				t.Errorf("launches = %d, want 1", installer.calls.Load())
			}
		})
	}
}

// The repair command quotes the running executable and the effective root for
// the platform shell, whatever the path holds.
func TestRepairCommandQuotesPathsWithSpacesAndSingleQuotes(t *testing.T) {
	for _, tc := range []struct {
		shell      string
		wantPrefix string
		wantInfix  string
		wantSuffix string
	}{
		{"linux", `'`, `ssr' sidecar install --dir '`, `'`},
		{"windows", `& '`, `ssr' sidecar install --dir '`, `'`},
	} {
		t.Run(tc.shell, func(t *testing.T) {
			vars, _ := setupVars(t, "never")
			home := t.TempDir()
			data := filepath.Join(home, "it's a data dir")
			vars["XDG_DATA_HOME"] = data
			root := filepath.Join(data, "sesame-street-reader")
			installer := newInstaller()
			t.Cleanup(func() { installer.finish(t) })
			exe := filepath.Join(t.TempDir(), "Program Files", "o'brien", "ssr")
			h := setupHost(t, vars, installer, func(cfg *mcpserver.Config) { cfg.Executable = exe; cfg.ShellGOOS = tc.shell })
			h.callMeta("server/discover", `{}`, noPromptMeta)
			response := h.callMeta("tools/call", measureCall{"measure_document"}.params(""), noPromptMeta)
			command := requireStage(t, response, "not_installed").Get("repair_command").String()
			want := func(path string) string {
				if tc.shell == "windows" {
					return "'" + strings.ReplaceAll(path, "'", "''") + "'"
				}
				return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
			}
			expected := want(exe) + " sidecar install --dir " + want(root)
			if tc.shell == "windows" {
				expected = "& " + expected
			}
			if command != expected {
				t.Errorf("repair_command =\n %s\nwant\n %s", command, expected)
			}
			if !strings.Contains(command, "it") || !strings.Contains(command, "Program Files") {
				t.Errorf("the command lost part of a path: %s", command)
			}
			if strings.Count(command, "'") < 4 {
				t.Errorf("both paths must be quoted: %s", command)
			}
		})
	}
}

// An invalid mode selects never and warns once on stderr, never on stdout.
func TestInvalidInstallModeWarnsOnceOnStderr(t *testing.T) {
	vars, _ := setupVars(t, "sometimes")
	installer := newInstaller()
	t.Cleanup(func() { installer.finish(t) })
	h := setupHost(t, vars, installer, nil)
	h.callMeta("server/discover", `{}`, promptMeta)
	for i := 0; i < 3; i++ {
		response := h.callMeta("tools/call", measureCall{"measure_document"}.params(""), promptMeta)
		requireNoPrompt(t, response)
		requireStage(t, response, "not_installed")
	}
	stdout := h.stdout()
	assertJSONRPCOnly(t, stdout)
	if strings.Contains(stdout, "is not valid; using never") {
		t.Error("the warning reached stdout")
	}
	if got := strings.Count(h.stderrText(), "is not valid; using never"); got != 1 {
		t.Errorf("stderr names the variable %d times, want one warning:\n%s", got, h.stderrText())
	}
	if installer.calls.Load() != 0 {
		t.Error("an invalid mode must behave as never")
	}
}

// Decision 18: setup details count toward both limits. A longer repair command
// leaves fewer index rows on the page, every page stays within both limits, and
// a walk still reaches every row.
func TestSetupDetailsCountTowardTheResultLimits(t *testing.T) {
	headings := longHeadings(120, 300)
	text := sectionsText(headings)
	firstPageRows := func(t *testing.T, vars map[string]string) (rows int, walked int) {
		installer := newInstaller()
		t.Cleanup(func() { installer.finish(t) })
		h := setupHost(t, vars, installer, nil)
		h.callMeta("server/discover", `{}`, noPromptMeta)
		start := 0
		for pages := 0; pages < 40; pages++ {
			args, _ := json.Marshal(map[string]any{"name": "measure_document", "arguments": map[string]any{"text": text, "index_start": start}})
			line := h.callMeta("tools/call", string(args), noPromptMeta)
			requireWithinLimits(t, line)
			if !gjson.Get(line, "result.structuredContent.setup.repair_command").Exists() {
				t.Fatalf("page %d has no repair command: %.300s", pages, line)
			}
			count := len(gjson.Get(line, "result.structuredContent.sections").Array())
			if pages == 0 {
				rows = count
			}
			walked += count
			next := gjson.Get(line, "result.structuredContent.next_index_start")
			if !next.Exists() {
				return rows, walked
			}
			start = int(next.Int())
		}
		t.Fatal("the walk did not end")
		return 0, 0
	}
	shortVars, _ := setupVars(t, "never")
	longVars, _ := setupVars(t, "never")
	longVars["XDG_DATA_HOME"] = filepath.Join(t.TempDir(), strings.Repeat(strings.Repeat("d", 200)+string(filepath.Separator), 10))
	shortRows, shortWalked := firstPageRows(t, shortVars)
	longRows, longWalked := firstPageRows(t, longVars)
	if shortWalked != len(headings) || longWalked != len(headings) {
		t.Fatalf("walks reached %d and %d rows, want %d", shortWalked, longWalked, len(headings))
	}
	if longRows >= shortRows {
		t.Fatalf("first page holds %d rows with a long repair command and %d with a short one; the setup block must count", longRows, shortRows)
	}
}

// The setup block of every stage matches the output schema each tool advertises.
func TestSetupBlockOfEveryStageMatchesTheAdvertisedOutputSchema(t *testing.T) {
	type scenario struct {
		name string
		mode string
		prep func(t *testing.T, vars map[string]string, root string)
		want string
	}
	for _, sc := range []scenario{
		{"skipped", "never", nil, "not_installed"},
		{"installing", "always", nil, "installing"},
		{"failed", "always", func(t *testing.T, _ map[string]string, root string) {
			run, err := sidecarsetup.Begin(root)
			if err != nil {
				t.Fatal(err)
			}
			run.Finish(errors.New("boom"))
		}, "failed"},
		{"override", "ask", func(_ *testing.T, vars map[string]string, _ string) {
			vars[syntaxsidecar.PythonEnv] = filepath.Join(vars["HOME"], "missing")
		}, "override"},
		{"ready", "ask", func(_ *testing.T, _ map[string]string, root string) { writeInterpreter(root) }, "ready"},
	} {
		t.Run(sc.name, func(t *testing.T) {
			vars, root := setupVars(t, sc.mode)
			if sc.prep != nil {
				sc.prep(t, vars, root)
			}
			installer := newInstaller()
			t.Cleanup(func() { installer.finish(t) })
			client := &modelClient{caps: bothModels}
			h := setupHost(t, vars, installer, func(cfg *mcpserver.Config) {
				cfg.Connect = connectModels(client)
				if sc.name == "override" {
					cfg.Connect = func(context.Context, sidecar.Config) (syntaxsidecar.Client, error) { return nil, os.ErrNotExist }
				}
			})
			h.callMeta("server/discover", `{}`, noPromptMeta)
			tools := h.callMeta("tools/list", `{}`, noPromptMeta)
			for _, tool := range []string{"measure_document", "measure_sections"} {
				var schema jsonschema.Schema
				if err := json.Unmarshal([]byte(gjson.Get(tools, fmt.Sprintf(`result.tools.#(name==%q).outputSchema`, tool)).Raw), &schema); err != nil {
					t.Fatal(err)
				}
				resolved, err := schema.Resolve(nil)
				if err != nil {
					t.Fatal(err)
				}
				response := h.callMeta("tools/call", measureCall{tool}.params(""), noPromptMeta)
				requireStage(t, response, sc.want)
				var instance any
				if err := json.Unmarshal([]byte(gjson.Get(response, "result.structuredContent").Raw), &instance); err != nil {
					t.Fatal(err)
				}
				if err := resolved.Validate(instance); err != nil {
					t.Errorf("%s: the result does not match its output schema: %v\n%s", tool, err, response)
				}
			}
		})
	}
}

// A measurement that began while an install ran and found no models must not
// start a second install, or ask for one, when that install finished before the
// measurement returned.
func TestAnInstallThatFinishesDuringAMeasurementIsNotStartedAgainOrAskedFor(t *testing.T) {
	for _, tc := range []struct {
		mode string
		meta string
	}{{"always", noPromptMeta}, {"ask", promptMeta}} {
		t.Run(tc.mode, func(t *testing.T) {
			vars, root := setupVars(t, tc.mode)
			installer := newInstaller()
			t.Cleanup(func() { installer.finish(t) })
			run, err := sidecarsetup.Begin(root)
			if err != nil {
				t.Fatal(err)
			}
			var once sync.Once
			h := setupHost(t, vars, installer, func(cfg *mcpserver.Config) {
				cfg.Measure = func(ctx context.Context, opts measure.Options, in measure.Input) (measure.Result, error) {
					// Without a managed interpreter this measures with Go-only
					// metrics, as the run that started during the install did.
					result, err := measure.Measure(ctx, opts, in)
					once.Do(func() {
						writeInterpreter(root)
						run.Finish(nil)
					})
					return result, err
				}
			})
			h.callMeta("server/discover", `{}`, tc.meta)
			response := h.callMeta("tools/call", measureCall{"measure_document"}.params(""), tc.meta)
			requireNoPrompt(t, response)
			requireStage(t, response, "ready")
			if got := installer.calls.Load(); got != 0 {
				t.Fatalf("launches = %d, want 0: the install had just finished", got)
			}
		})
	}
}

// A host may decode the arguments and encode them again in another key order on
// the retry. The retry still answers the same question.
func TestAnApprovalSurvivesAHostReorderingTheArgumentKeys(t *testing.T) {
	vars, _ := setupVars(t, "ask")
	installer := newInstaller()
	t.Cleanup(func() { installer.finish(t) })
	h := setupHost(t, vars, installer, nil)
	h.callMeta("server/discover", `{}`, promptMeta)
	first := fmt.Sprintf(`{"name":"measure_sections","arguments":{"text":%q,"sections":[0]}}`, setupDocument)
	state := requirePrompt(t, h.callMeta("tools/call", first, promptMeta))
	reordered := fmt.Sprintf(`{"name":"measure_sections","arguments":{"sections":[ 0 ],"text":%q},"requestState":%q,"inputResponses":{"model_setup":{"action":"accept","content":{"install":true}}}}`, setupDocument, state)
	requireStage(t, h.callMeta("tools/call", reordered, promptMeta), "installing")
	if installer.calls.Load() != 1 {
		t.Fatalf("launches = %d, want 1", installer.calls.Load())
	}
}
