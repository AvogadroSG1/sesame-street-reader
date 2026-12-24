package features

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/cucumber/godog"
	"github.com/tidwall/gjson"
)

// mcpTimeout bounds every wait on the server. Model start-up on a slow machine
// is the longest legitimate wait.
const mcpTimeout = 5 * time.Minute

// mcpFixtureDir holds the discovery fixtures, written by hand from the decision
// documents. They never come from the server's own output.
var mcpFixtureDir = filepath.Join("..", "internal", "mcpserver", "testdata")

var (
	faultBinaryOnce sync.Once
	faultBinaryPath string
	faultBinaryErr  error
)

// mcpSession is one `sesame-street-reader mcp` child process and the raw bytes
// it wrote to stdout.
type mcpSession struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stderr  *syncBuffer
	lines   chan string
	raw     syncBuffer
	exited  chan struct{}
	exitErr error
	nextID  int
	modern  bool // calls carry the 2026-07-28 _meta
	// caps is the JSON of the client capabilities a 2026-07-28 call declares.
	caps string
	// lastParams are the params of the last call, before any _meta was added.
	lastParams string
	// elicitations are the server's elicitation/create requests, as received.
	elicitations []string
	response     string
	// pages and cli hold a walk of the Section index and the CLI
	// output it is compared with.
	pages []string
	cli   string
	// toolIDs are the ids of the tools/call requests the host sent.
	toolIDs []int
}

// syncBuffer is a bytes.Buffer safe for a copying goroutine and a reader.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func registerMCPSteps(sc *godog.ScenarioContext, w *world) {
	sc.Step(`^the MCP server is running$`, func() error { return w.startMCP(binary) })
	registerMCPGrantSteps(sc, w)
	registerMCPPagingSteps(sc, w)
	registerMCPSectionSteps(sc, w)
	registerMCPSettingsSteps(sc, w)
	registerMCPUpdateSteps(sc, w)
	registerMCPIfMatchSteps(sc, w)
	registerMCPWorkflowSteps(sc, w)
	registerMCPConsentSteps(sc, w)
	registerMCPSkillSteps(sc, w)
	registerMCPTelemetrySteps(sc, w)
	sc.Step(`^the MCP server built with the "([^"]*)" tag is running$`, w.startTaggedMCP)
	sc.Step(`^the host sends the request:$`, w.hostSendsRequest)
	sc.Step(`^the host sends the notification:$`, w.hostSendsNotification)
	sc.Step(`^the host discovers the server on the 2026-07-28 path$`, w.hostDiscovers)
	sc.Step(`^the host initializes with protocol version "([^"]*)"$`, w.hostInitializes)
	sc.Step(`^the host lists the tools$`, w.hostListsTools)
	sc.Step(`^the host calls the tool "([^"]*)" with the arguments:$`, w.hostCallsTool)
	sc.Step(`^the server instructions equal the fixture "([^"]*)"$`, w.instructionsEqualFixture)
	sc.Step(`^the tool "([^"]*)" matches the fixture "([^"]*)"$`, w.toolMatchesFixture)
	sc.Step(`^the tool result is not an error$`, func() error { return w.toolResultIsError(false) })
	sc.Step(`^the tool result is an error$`, func() error { return w.toolResultIsError(true) })
	sc.Step(`^the tool result text contains "([^"]*)"$`, w.toolResultTextContains)
	sc.Step(`^the tool result carries the same compact JSON as structured content and text$`, w.toolResultCopiesMatch)
	sc.Step(`^the shared values equal the output of "([^"]*)"$`, w.sharedValuesEqualCLI)
	sc.Step(`^the server stops cleanly when the host closes stdin$`, w.serverStopsCleanly)
	sc.Step(`^every line the server wrote to stdout is a JSON-RPC message$`, w.stdoutIsOnlyJSONRPC)
}

// mcpEnv is the environment the child starts with: the scenario's isolated base,
// the Sidecar settings a CLI run gets, then the scenario's own overrides.
func (w *world) mcpEnv() []string {
	env := w.baseEnv()
	for _, key := range []string{"XDG_RUNTIME_DIR", "SESAME_SIDECAR_IDLE_TIMEOUT"} {
		if value := os.Getenv(key); value != "" {
			env = append(env, key+"="+value)
		}
	}
	return append(env, w.env...)
}

func (w *world) startTaggedMCP(tag string) error {
	faultBinaryOnce.Do(func() {
		dir, err := os.MkdirTemp("", "ssr-bdd-fault")
		if err != nil {
			faultBinaryErr = err
			return
		}
		faultBinaryPath = filepath.Join(dir, "sesame-street-reader-"+tag+exeSuffix())
		build := exec.Command("go", "build", "-tags", tag, "-o", faultBinaryPath, "..")
		build.Stderr = os.Stderr
		faultBinaryErr = build.Run()
	})
	if faultBinaryErr != nil {
		return fmt.Errorf("build the %s test binary: %w", tag, faultBinaryErr)
	}
	return w.startMCP(faultBinaryPath)
}

func (w *world) startMCP(exe string, args ...string) error {
	cmd := exec.Command(exe, append([]string{"mcp"}, args...)...)
	cmd.Dir = w.work
	cmd.Env = w.mcpEnv()
	hostProcessGroup(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	session := &mcpSession{cmd: cmd, stdin: stdin, stderr: &syncBuffer{}, lines: make(chan string, 256), exited: make(chan struct{})}
	cmd.Stderr = session.stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		reader := bufio.NewReader(stdout)
		for {
			chunk, err := reader.ReadString('\n')
			if chunk != "" {
				_, _ = session.raw.Write([]byte(chunk))
				if strings.HasSuffix(chunk, "\n") {
					session.lines <- strings.TrimSuffix(chunk, "\n")
				}
			}
			if err != nil {
				close(session.lines)
				return
			}
		}
	}()
	go func() {
		session.exitErr = cmd.Wait()
		close(session.exited)
	}()
	w.mcp = session
	return nil
}

// stopMCP makes sure no child outlives its scenario.
func (w *world) stopMCP() {
	session := w.mcp
	if session == nil {
		return
	}
	_ = session.stdin.Close()
	select {
	case <-session.exited:
	case <-time.After(10 * time.Second):
		_ = session.cmd.Process.Kill()
		<-session.exited
	}
	w.mcp = nil
}

func (w *world) session() (*mcpSession, error) {
	if w.mcp == nil {
		return nil, errors.New("the MCP server is not running")
	}
	return w.mcp, nil
}

// send writes one JSON-RPC message as a single line.
func (s *mcpSession) send(message string) error {
	var compact bytes.Buffer
	if err := json.Compact(&compact, []byte(message)); err != nil {
		return fmt.Errorf("invalid JSON-RPC message: %w\n%s", err, message)
	}
	compact.WriteByte('\n')
	_, err := s.stdin.Write(compact.Bytes())
	return err
}

// await returns the response whose id is id, skipping other server messages.
func (s *mcpSession) await(id int) (string, error) {
	deadline := time.After(mcpTimeout)
	for {
		select {
		case line, ok := <-s.lines:
			if !ok {
				return "", fmt.Errorf("the server closed stdout before answering request %d\nstderr: %s", id, s.stderr.String())
			}
			parsed := gjson.Parse(line)
			if parsed.Get("id").Exists() && parsed.Get("id").Int() == int64(id) && !parsed.Get("method").Exists() {
				s.response = line
				return line, nil
			}
		case <-deadline:
			return "", fmt.Errorf("no answer to request %d within %s\nstderr: %s", id, mcpTimeout, s.stderr.String())
		}
	}
}

// call sends a request with the next id and waits for its response. The
// response also becomes the scenario's stdout, so the JSON steps read it.
func (w *world) call(method string, params string) (string, error) {
	session, err := w.session()
	if err != nil {
		return "", err
	}
	session.nextID++
	id := session.nextID
	if method == "tools/call" {
		session.toolIDs = append(session.toolIDs, id)
	}
	session.lastParams = params
	if session.modern {
		params = withModernMeta(params, session.caps)
	}
	message := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":%q,"params":%s}`, id, method, params)
	if err := session.send(message); err != nil {
		return "", err
	}
	response, err := session.await(id)
	if err != nil {
		return "", err
	}
	w.stdout = response
	return response, nil
}

// withModernMeta adds the 2026-07-28 per-request _meta to a params object. caps
// is the JSON of the client capabilities, and empty means none.
func withModernMeta(params, caps string) string {
	if caps == "" {
		caps = "{}"
	}
	meta := `{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":` + caps + `}`
	if params == "" || params == "{}" {
		return `{"_meta":` + meta + `}`
	}
	return `{"_meta":` + meta + `,` + strings.TrimPrefix(params, "{")
}

func (w *world) hostSendsRequest(body *godog.DocString) error {
	session, err := w.session()
	if err != nil {
		return err
	}
	id := gjson.Get(body.Content, "id")
	if !id.Exists() {
		return errors.New("the request has no id")
	}
	session.nextID = int(id.Int())
	session.modern = gjson.Get(body.Content, "params._meta").Exists()
	if err := session.send(body.Content); err != nil {
		return err
	}
	response, err := session.await(session.nextID)
	if err != nil {
		return err
	}
	w.stdout = response
	return nil
}

func (w *world) hostSendsNotification(body *godog.DocString) error {
	session, err := w.session()
	if err != nil {
		return err
	}
	return session.send(body.Content)
}

func (w *world) hostDiscovers() error {
	session, err := w.session()
	if err != nil {
		return err
	}
	session.modern = true
	_, err = w.call("server/discover", `{}`)
	return err
}

func (w *world) hostInitializes(version string) error {
	session, err := w.session()
	if err != nil {
		return err
	}
	session.modern = false
	params := fmt.Sprintf(`{"protocolVersion":%q,"capabilities":{},"clientInfo":{"name":"bdd-host","version":"1"}}`, version)
	if _, err := w.call("initialize", params); err != nil {
		return err
	}
	return session.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
}

func (w *world) hostListsTools() error {
	_, err := w.call("tools/list", `{}`)
	return err
}

func (w *world) hostCallsTool(name string, arguments *godog.DocString) error {
	var compact bytes.Buffer
	if err := json.Compact(&compact, []byte(arguments.Content)); err != nil {
		return err
	}
	_, err := w.call("tools/call", fmt.Sprintf(`{"name":%q,"arguments":%s}`, name, compact.String()))
	return err
}

func mcpFixture(name string) (string, error) {
	data, err := os.ReadFile(filepath.Join(mcpFixtureDir, name))
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(string(data), "\n"), nil
}

func (w *world) instructionsEqualFixture(name string) error {
	want, err := mcpFixture(name)
	if err != nil {
		return err
	}
	got := gjson.Get(w.stdout, "result.instructions")
	if !got.Exists() || got.String() != want {
		return fmt.Errorf("instructions differ from fixture %s\n got: %q\nwant: %q", name, got.String(), want)
	}
	return nil
}

func (w *world) toolMatchesFixture(tool, name string) error {
	text, err := mcpFixture(name)
	if err != nil {
		return err
	}
	var want struct {
		Name                   string `json:"name"`
		Title                  string `json:"title"`
		Description            string `json:"description"`
		PathDescription        string `json:"path_description"`
		TextDescription        string `json:"text_description"`
		DirectoryDescription   string `json:"directory_description"`
		IndexStartDescription  string `json:"index_start_description"`
		SectionsDescription    string `json:"sections_description"`
		IncludeTextDescription string `json:"include_text_description"`
		FileDescription        string `json:"file_description"`
		Annotations            struct {
			Title           string `json:"title"`
			ReadOnlyHint    bool   `json:"readOnlyHint"`
			DestructiveHint bool   `json:"destructiveHint"`
			IdempotentHint  bool   `json:"idempotentHint"`
			OpenWorldHint   bool   `json:"openWorldHint"`
		} `json:"annotations"`
	}
	if err := json.Unmarshal([]byte(text), &want); err != nil {
		return err
	}
	got := gjson.Get(w.stdout, fmt.Sprintf(`result.tools.#(name==%q)`, tool))
	if !got.Exists() {
		return fmt.Errorf("tool %q is not listed:\n%s", tool, w.stdout)
	}
	checks := []struct {
		field string
		want  any
	}{
		{"title", want.Title},
		{"description", want.Description},
		{"annotations.title", want.Annotations.Title},
		{"annotations.readOnlyHint", want.Annotations.ReadOnlyHint},
		{"annotations.destructiveHint", want.Annotations.DestructiveHint},
		{"annotations.idempotentHint", want.Annotations.IdempotentHint},
		{"annotations.openWorldHint", want.Annotations.OpenWorldHint},
	}
	// Each tool has its own extra parameters; the fixture names which.
	if want.IndexStartDescription != "" {
		checks = append(checks, struct {
			field string
			want  any
		}{"inputSchema.properties.index_start.description", want.IndexStartDescription})
	}
	for _, extra := range []struct{ field, want string }{
		{"inputSchema.properties.path.description", want.PathDescription},
		{"inputSchema.properties.text.description", want.TextDescription},
		{"inputSchema.properties.directory.description", want.DirectoryDescription},
		{"inputSchema.properties.sections.description", want.SectionsDescription},
		{"inputSchema.properties.include_text.description", want.IncludeTextDescription},
		{"inputSchema.properties.file.description", want.FileDescription},
	} {
		if extra.want != "" {
			checks = append(checks, struct {
				field string
				want  any
			}{extra.field, extra.want})
		}
	}
	for _, check := range checks {
		value := got.Get(check.field)
		if !value.Exists() || !reflect.DeepEqual(value.Value(), check.want) {
			return fmt.Errorf("tool %s %s = %v, fixture %s says %v", tool, check.field, value.Value(), name, check.want)
		}
	}
	return nil
}

func (w *world) toolResultIsError(want bool) error {
	result := gjson.Get(w.stdout, "result")
	if !result.Exists() {
		return fmt.Errorf("the response has no result:\n%s", w.stdout)
	}
	if got := result.Get("isError").Bool(); got != want {
		return fmt.Errorf("isError = %v, want %v:\n%s", got, want, w.stdout)
	}
	if want && !gjson.Get(w.stdout, "result.content.0.text").Exists() {
		return fmt.Errorf("an error result must carry a text hint:\n%s", w.stdout)
	}
	return nil
}

func (w *world) toolResultTextContains(want string) error {
	text := gjson.Get(w.stdout, "result.content.0.text").String()
	if !strings.Contains(text, want) {
		return fmt.Errorf("tool result text %q does not contain %q", text, want)
	}
	return nil
}

func (w *world) toolResultCopiesMatch() error {
	content := gjson.Get(w.stdout, "result.content")
	if !content.IsArray() || len(content.Array()) != 1 || content.Get("0.type").String() != "text" {
		return fmt.Errorf("want exactly one text block, got %s", content.Raw)
	}
	structured := gjson.Get(w.stdout, "result.structuredContent")
	if !structured.Exists() {
		return errors.New("the result has no structuredContent")
	}
	if text := content.Get("0.text").String(); text != structured.Raw {
		return fmt.Errorf("the text block differs from structuredContent\ntext:       %s\nstructured: %s", text, structured.Raw)
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, []byte(structured.Raw)); err != nil || compact.String() != structured.Raw {
		return errors.New("structuredContent is not compact JSON")
	}
	return nil
}

// sharedValuesEqualCLI runs the CLI on the same input, settings and model state
// and compares the values the tool shares with its JSON: the Document object,
// the Section count, and each Section's heading and Sentence count.
func (w *world) sharedValuesEqualCLI(command string) error {
	tool := w.stdout
	if err := w.iRun(command); err != nil {
		return err
	}
	if w.exitCode != 0 {
		return fmt.Errorf("%s exited %d:\n%s", command, w.exitCode, w.stderr)
	}
	cli := w.stdout
	w.stdout = tool

	if !gjson.Valid(cli) {
		return fmt.Errorf("the CLI output is not JSON:\n%s", cli)
	}
	var toolDocument, cliDocument any
	if err := json.Unmarshal([]byte(gjson.Get(tool, "result.structuredContent.document").Raw), &toolDocument); err != nil {
		return fmt.Errorf("the tool result has no document: %w", err)
	}
	if err := json.Unmarshal([]byte(gjson.Get(cli, "document").Raw), &cliDocument); err != nil {
		return err
	}
	if !reflect.DeepEqual(toolDocument, cliDocument) {
		return fmt.Errorf("document differs\n tool: %s\n  cli: %s", gjson.Get(tool, "result.structuredContent.document").Raw, gjson.Get(cli, "document").Raw)
	}
	cliSections := gjson.Get(cli, "sections").Array()
	if got := gjson.Get(tool, "result.structuredContent.section_count").Int(); got != int64(len(cliSections)) {
		return fmt.Errorf("section_count = %d, the CLI has %d Sections", got, len(cliSections))
	}
	rows := gjson.Get(tool, "result.structuredContent.sections").Array()
	if len(rows) != len(cliSections) {
		return fmt.Errorf("the index has %d rows, the CLI has %d Sections", len(rows), len(cliSections))
	}
	for i, section := range cliSections {
		if rows[i].Get("position").Int() != int64(i) ||
			rows[i].Get("heading").String() != section.Get("title").String() ||
			rows[i].Get("sentences").Int() != section.Get("sentences").Int() {
			return fmt.Errorf("index row %d = %s, the CLI Section is %s", i, rows[i].Raw, section.Raw)
		}
	}
	return nil
}

func (w *world) serverStopsCleanly() error {
	session, err := w.session()
	if err != nil {
		return err
	}
	_ = session.stdin.Close()
	select {
	case <-session.exited:
	case <-time.After(30 * time.Second):
		_ = session.cmd.Process.Kill()
		return errors.New("the server did not stop after stdin closed")
	}
	w.stderr = session.stderr.String()
	if session.exitErr != nil {
		return fmt.Errorf("the server exited with %v\nstderr: %s", session.exitErr, w.stderr)
	}
	return nil
}

// stdoutIsOnlyJSONRPC fails on any byte of stdout that is not part of a
// newline-terminated JSON-RPC 2.0 message.
func (w *world) stdoutIsOnlyJSONRPC() error {
	session, err := w.session()
	if err != nil {
		return err
	}
	// Let the reader goroutine drain a process that has already exited.
	select {
	case <-session.exited:
		time.Sleep(50 * time.Millisecond)
	default:
	}
	return checkJSONRPCStream(session.raw.String())
}

// checkJSONRPCStream accepts only whole lines, each one a JSON object that is a
// request, a notification, a response or an error of JSON-RPC 2.0.
func checkJSONRPCStream(raw string) error {
	if raw == "" {
		return errors.New("the server wrote nothing to stdout")
	}
	if !strings.HasSuffix(raw, "\n") {
		return fmt.Errorf("stdout ends inside a message: %q", raw)
	}
	for number, line := range strings.Split(strings.TrimSuffix(raw, "\n"), "\n") {
		var message struct {
			JSONRPC string          `json:"jsonrpc"`
			Method  *string         `json:"method"`
			ID      json.RawMessage `json:"id"`
			Params  json.RawMessage `json:"params"`
			Result  json.RawMessage `json:"result"`
			Error   json.RawMessage `json:"error"`
		}
		decoder := json.NewDecoder(strings.NewReader(line))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&message); err != nil || decoder.More() {
			return fmt.Errorf("stdout line %d is not a JSON-RPC message: %q", number+1, line)
		}
		isRequest := message.Method != nil
		isResponse := message.ID != nil && (message.Result != nil || message.Error != nil)
		if message.JSONRPC != "2.0" || (!isRequest && !isResponse) {
			return fmt.Errorf("stdout line %d is not a JSON-RPC 2.0 message: %q", number+1, line)
		}
	}
	return nil
}
