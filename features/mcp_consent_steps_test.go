package features

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/cucumber/godog"
	"github.com/tidwall/gjson"
)

// The files the stand-in installer reads. A file's presence is a switch the
// scenario flips while the detached installer runs.
const (
	standInHold  = "hold"
	standInFail  = "fail"
	standInCalls = "calls.txt"
)

const standInUV = `#!/bin/sh
# The stand-in for uv: it records the call, can hold until released or fail, and
# otherwise lays down the stand-in interpreter. It downloads nothing.
dir='%s'
echo "$*" >> "$dir/%s"
project=""
while [ $# -gt 0 ]; do
  if [ "$1" = "--project" ]; then project="$2"; fi
  shift
done
while [ -f "$dir/%s" ]; do sleep 0.05; done
if [ -f "$dir/%s" ]; then
  echo "stand-in uv: the package index is unreachable" >&2
  exit 1
fi
mkdir -p "$project/.venv/bin"
cp "$dir/stand-in-python" "$project/.venv/bin/python"
chmod +x "$project/.venv/bin/python"
exit 0
`

const standInPython = "#!/bin/sh\nexit 0\n"

// standInRealPython hands every call to the real Sidecar, except the model
// prefetch, which would download.
const standInRealPython = `#!/bin/sh
case "$1" in
  *prefetch_gliner.py) exit 0 ;;
esac
exec '%s' "$@"
`

func registerMCPConsentSteps(sc *godog.ScenarioContext, w *world) {
	sc.Step(`^a stand-in installer on PATH that (holds until released|fails|succeeds)$`, w.aStandInInstaller)
	sc.Step(`^the stand-in installer is released$`, func() error { return os.Remove(w.standInFile(standInHold)) })
	sc.Step(`^the stand-in installer now succeeds$`, func() error {
		for _, name := range []string{standInFail, standInHold} {
			if err := os.Remove(w.standInFile(name)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		return nil
	})
	sc.Step(`^the stand-in interpreter is the real Sidecar$`, w.standInIsRealSidecar)
	sc.Step(`^the stand-in interpreter is installed under the data directory$`, w.standInInstalled)
	sc.Step(`^the stand-in installer was started (\d+) times?$`, w.standInStarted)

	sc.Step(`^the host discovers the server on the 2026-07-28 path declaring form elicitation$`, w.hostDiscoversWithForms)
	sc.Step(`^the host initializes with protocol version "([^"]*)" declaring form elicitation$`, w.hostInitializesWithForms)
	sc.Step(`^the host calls the tool "([^"]*)" again$`, w.hostCallsAgain)
	sc.Step(`^the host calls the tool "([^"]*)" answering the elicitation with "([^"]*)" and the arguments:$`, w.hostCallsAnswering)
	sc.Step(`^the host (approves|declines|cancels) the setup prompt$`, w.hostAnswersPrompt)
	sc.Step(`^the host retries with a forged requestState$`, w.hostRetriesForged)
	sc.Step(`^the host never retries$`, func() error { return nil })
	sc.Step(`^a second MCP server is running$`, w.secondMCPServer)
	sc.Step(`^the MCP server is killed$`, w.killMCP)

	sc.Step(`^the result asks for approval$`, w.resultAsksForApproval)
	sc.Step(`^the result does not ask for approval$`, w.resultDoesNotAsk)
	sc.Step(`^the approval question warns that setup downloads several GB, writes local files and continues after the host exits$`, w.approvalQuestionWarns)
	sc.Step(`^the server sent (\d+) elicitation requests?$`, w.serverSentElicitations)
	sc.Step(`^the elicitation request is a form with one boolean named "([^"]*)"$`, w.elicitationIsOneBoolean)

	sc.Step(`^the setup stage is "([^"]*)"$`, w.setupStageIs)
	sc.Step(`^the setup (reason|next step|detail) contains "([^"]*)"$`, w.setupFieldContains)
	sc.Step(`^the setup detail is not empty$`, func() error { return w.setupFieldContains("detail", "") })
	sc.Step(`^the setup has no repair command$`, w.setupHasNoRepairCommand)
	sc.Step(`^the setup repair command is:$`, w.setupRepairCommandIs)
	sc.Step(`^the setup repair command starts with the running executable quoted for the platform shell$`, w.setupRepairCommandStarts)
	sc.Step(`^the setup models report "(spacy|gliner)" (available|unavailable)$`, w.setupModelReports)
	sc.Step(`^the result keeps the Go metrics$`, w.resultKeepsGoMetrics)
	sc.Step(`^every metric of the document is available$`, w.everyMetricAvailable)

	sc.Step(`^the install state has outcome "([^"]*)"$`, func(outcome string) error { return w.installStateIs(outcome) })
	sc.Step(`^within (\d+) seconds the install state has outcome "([^"]*)"$`, w.installStateWithin)
	sc.Step(`^the install state file does not exist$`, w.installStateAbsent)
	sc.Step(`^the managed Sidecar interpreter (exists|does not exist)$`, w.managedInterpreter)
	sc.Step(`^I run the setup repair command in a shell$`, w.runRepairInShell)
	sc.Step(`^stderr mentions "([^"]*)" exactly once$`, w.stderrMentionsOnce)
}

// --- the stand-in installer ---

func (w *world) standInDir() string { return filepath.Join(filepath.Dir(w.work), "stand-in-installer") }

func (w *world) standInFile(name string) string { return filepath.Join(w.standInDir(), name) }

func (w *world) aStandInInstaller(kind string) error {
	if runtime.GOOS == "windows" {
		return errors.New("the stand-in installer is a POSIX shell script: tag the scenario @unix")
	}
	dir := w.standInDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	script := fmt.Sprintf(standInUV, dir, standInCalls, standInHold, standInFail)
	if err := os.WriteFile(filepath.Join(dir, "uv"), []byte(script), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "stand-in-python"), []byte(standInPython), 0o755); err != nil {
		return err
	}
	switch kind {
	case "holds until released":
		if err := os.WriteFile(w.standInFile(standInHold), nil, 0o644); err != nil {
			return err
		}
	case "fails":
		if err := os.WriteFile(w.standInFile(standInFail), nil, 0o644); err != nil {
			return err
		}
	}
	w.cleanups = append(w.cleanups, w.releaseInstallers)
	return w.setEnv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// releaseInstallers lets a held installer finish and waits until none is alive,
// so no detached process outlives its scenario's folders.
func (w *world) releaseInstallers() {
	_ = os.Remove(w.standInFile(standInHold))
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		state, _ := w.readInstallState()
		if outcome := state.Get("outcome").String(); outcome != "installing" && outcome != "starting" {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (w *world) standInIsRealSidecar() error {
	python, err := w.realSidecarEnv()
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(w.standInDir(), "stand-in-python"), []byte(fmt.Sprintf(standInRealPython, python)), 0o755)
}

func (w *world) standInInstalled() error {
	target := filepath.Join(w.sidecarRoot(), "sidecar", ".venv", "bin", "python")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, []byte(standInPython), 0o755)
}

// standInStarted counts the uv sync calls. A positive count waits for it to
// appear, then waits a moment for any extra call before it is believed.
func (w *world) standInStarted(want int) error {
	count := func() int {
		data, _ := os.ReadFile(w.standInFile(standInCalls))
		n := 0
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "sync ") {
				n++
			}
		}
		return n
	}
	deadline := time.Now().Add(20 * time.Second)
	for want > 0 && count() < want && time.Now().Before(deadline) {
		time.Sleep(25 * time.Millisecond)
	}
	time.Sleep(400 * time.Millisecond)
	if got := count(); got != want {
		return fmt.Errorf("the stand-in installer synced %d times, want %d", got, want)
	}
	return nil
}

// sidecarRoot is the Sidecar root the server under test selects.
func (w *world) sidecarRoot() string {
	data := filepath.Join(filepath.Dir(w.work), ".local", "share")
	for _, entry := range w.env {
		if value, ok := strings.CutPrefix(entry, "XDG_DATA_HOME="); ok {
			data = value
		}
	}
	return filepath.Join(data, "sesame-street-reader")
}

// --- hosts ---

const formElicitation = `{"elicitation":{"form":{}}}`

func (w *world) hostDiscoversWithForms() error {
	session, err := w.session()
	if err != nil {
		return err
	}
	session.caps = formElicitation
	return w.hostDiscovers()
}

func (w *world) hostInitializesWithForms(version string) error {
	session, err := w.session()
	if err != nil {
		return err
	}
	session.modern = false
	params := fmt.Sprintf(`{"protocolVersion":%q,"capabilities":{"elicitation":{}},"clientInfo":{"name":"bdd-host","version":"1"}}`, version)
	if _, err := w.call("initialize", params); err != nil {
		return err
	}
	return session.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
}

// hostCallsAgain repeats the last tool call as first sent, without any answer.
func (w *world) hostCallsAgain(string) error {
	session, err := w.session()
	if err != nil {
		return err
	}
	var params map[string]json.RawMessage
	if err := json.Unmarshal([]byte(session.lastParams), &params); err != nil {
		return err
	}
	delete(params, "requestState")
	delete(params, "inputResponses")
	encoded, err := json.Marshal(params)
	if err != nil {
		return err
	}
	_, err = w.call("tools/call", string(encoded))
	return err
}

// hostAnswersPrompt retries the last call with the answer to the prompt and the
// requestState the server issued.
func (w *world) hostAnswersPrompt(verb string) error {
	state := gjson.Get(w.stdout, "result.requestState").String()
	if state == "" {
		return fmt.Errorf("the last response asked for nothing:\n%s", w.stdout)
	}
	answer := map[string]string{
		"approves": `{"action":"accept","content":{"install":true}}`,
		"declines": `{"action":"decline"}`,
		"cancels":  `{"action":"cancel"}`,
	}[verb]
	return w.retryWith(state, answer)
}

func (w *world) hostRetriesForged() error {
	return w.retryWith("model-setup:forged", `{"action":"accept","content":{"install":true}}`)
}

func (w *world) retryWith(state, answer string) error {
	session, err := w.session()
	if err != nil {
		return err
	}
	var params map[string]json.RawMessage
	if err := json.Unmarshal([]byte(session.lastParams), &params); err != nil {
		return err
	}
	params["requestState"], _ = json.Marshal(state)
	params["inputResponses"] = json.RawMessage(`{"model_setup":` + answer + `}`)
	encoded, err := json.Marshal(params)
	if err != nil {
		return err
	}
	_, err = w.call("tools/call", string(encoded))
	return err
}

// hostCallsAnswering is a legacy host: the server asks over stdio and this host
// answers the elicitation/create request before the tool result arrives.
func (w *world) hostCallsAnswering(name, action string, arguments *godog.DocString) error {
	session, err := w.session()
	if err != nil {
		return err
	}
	session.nextID++
	id := session.nextID
	params := fmt.Sprintf(`{"name":%q,"arguments":%s}`, name, arguments.Content)
	session.lastParams = params
	message := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":%s}`, id, params)
	if err := session.send(message); err != nil {
		return err
	}
	deadline := time.After(mcpTimeout)
	for {
		select {
		case line, ok := <-session.lines:
			if !ok {
				return fmt.Errorf("the server closed stdout before answering\nstderr: %s", session.stderr.String())
			}
			parsed := gjson.Parse(line)
			if parsed.Get("method").String() == "elicitation/create" {
				session.elicitations = append(session.elicitations, line)
				result := fmt.Sprintf(`{"action":%q}`, action)
				if action == "accept" {
					result = `{"action":"accept","content":{"install":true}}`
				}
				reply := fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":%s}`, parsed.Get("id").Raw, result)
				if err := session.send(reply); err != nil {
					return err
				}
				continue
			}
			if parsed.Get("id").Exists() && parsed.Get("id").Int() == int64(id) && !parsed.Get("method").Exists() {
				w.stdout = line
				session.response = line
				return nil
			}
		case <-deadline:
			return fmt.Errorf("no answer to request %d within %s", id, mcpTimeout)
		}
	}
}

func (w *world) secondMCPServer() error {
	if w.mcp != nil {
		w.mcpOthers = append(w.mcpOthers, w.mcp)
		w.mcp = nil
		w.cleanups = append(w.cleanups, func() {
			for _, other := range w.mcpOthers {
				_ = other.stdin.Close()
				select {
				case <-other.exited:
				case <-time.After(10 * time.Second):
					_ = other.cmd.Process.Kill()
				}
			}
			w.mcpOthers = nil
		})
	}
	return w.startMCP(binary)
}

func (w *world) killMCP() error {
	session, err := w.session()
	if err != nil {
		return err
	}
	// A host that dies takes its process group with it.
	if err := killHostGroup(session.cmd); err != nil {
		return err
	}
	<-session.exited
	w.mcp = nil
	return nil
}

// --- results ---

func (w *world) resultAsksForApproval() error {
	response := w.stdout
	if !gjson.Get(response, "result.inputRequests.model_setup").Exists() || gjson.Get(response, "result.resultType").String() != "input_required" {
		return fmt.Errorf("the result does not ask for approval:\n%s", response)
	}
	if content := gjson.Get(response, "result.content"); content.Exists() && content.Type != gjson.Null {
		return fmt.Errorf("an input-required result must carry no content:\n%s", response)
	}
	if gjson.Get(response, "result.requestState").String() == "" {
		return fmt.Errorf("the prompt has no requestState:\n%s", response)
	}
	return nil
}

func (w *world) resultDoesNotAsk() error {
	if gjson.Get(w.stdout, "result.inputRequests").Exists() {
		return fmt.Errorf("the result asks for approval:\n%s", w.stdout)
	}
	return nil
}

func (w *world) approvalQuestionWarns() error {
	request := gjson.Get(w.stdout, "result.inputRequests.model_setup")
	if request.Get("method").String() != "elicitation/create" || request.Get("params.mode").String() != "form" {
		return fmt.Errorf("the question is not a form elicitation: %s", request.Raw)
	}
	message := request.Get("params.message").String()
	for _, want := range []string{"downloads several GB", "writes local files", "continues in the background after the host exits"} {
		if !strings.Contains(message, want) {
			return fmt.Errorf("the question %q does not say %q", message, want)
		}
	}
	return nil
}

func (w *world) serverSentElicitations(want int) error {
	session, err := w.session()
	if err != nil {
		return err
	}
	if got := len(session.elicitations); got != want {
		return fmt.Errorf("the server sent %d elicitation requests, want %d", got, want)
	}
	return nil
}

func (w *world) elicitationIsOneBoolean(name string) error {
	session, err := w.session()
	if err != nil {
		return err
	}
	if len(session.elicitations) == 0 {
		return errors.New("the server sent no elicitation request")
	}
	request := gjson.Parse(session.elicitations[0])
	schema := request.Get("params.requestedSchema")
	properties := schema.Get("properties").Map()
	if request.Get("params.mode").String() != "form" || len(properties) != 1 || schema.Get("properties."+name+".type").String() != "boolean" {
		return fmt.Errorf("the request is not a form with one boolean %q: %s", name, request.Raw)
	}
	return nil
}

func (w *world) setup() gjson.Result {
	return gjson.Get(w.stdout, "result.structuredContent.setup")
}

func (w *world) setupStageIs(want string) error {
	setup := w.setup()
	if !setup.Exists() {
		return fmt.Errorf("the result has no setup block:\n%s", w.stdout)
	}
	if got := setup.Get("stage").String(); got != want {
		return fmt.Errorf("setup stage = %q, want %q:\n%s", got, want, setup.Raw)
	}
	return nil
}

func (w *world) setupFieldContains(field, want string) error {
	key := map[string]string{"reason": "reason", "next step": "next_step", "detail": "detail"}[field]
	got := w.setup().Get(key).String()
	if got == "" || !strings.Contains(got, want) {
		return fmt.Errorf("setup %s = %q, want it to contain %q", field, got, want)
	}
	return nil
}

func (w *world) setupHasNoRepairCommand() error {
	setup := w.setup()
	if setup.Get("repair_command").Exists() || strings.Contains(setup.Raw, "sidecar install") {
		return fmt.Errorf("the setup block suggests a managed install:\n%s", setup.Raw)
	}
	return nil
}

func (w *world) setupRepairCommandIs(body *godog.DocString) error {
	want := strings.ReplaceAll(strings.TrimSpace(body.Content), "{binary}", binary)
	want = strings.ReplaceAll(want, "{root}", filepath.Dir(w.work))
	if got := w.setup().Get("repair_command").String(); got != want {
		return fmt.Errorf("repair_command =\n %s\nwant\n %s", got, want)
	}
	return nil
}

var (
	unixRepair    = regexp.MustCompile(`^'(.+)' sidecar install --dir '(.+)'$`)
	windowsRepair = regexp.MustCompile(`^& '(.+)' sidecar install --dir '(.+)'$`)
)

// setupRepairCommandStarts checks the shape of the command for this OS's shell
// and that it names the running executable.
func (w *world) setupRepairCommandStarts() error {
	command := w.setup().Get("repair_command").String()
	pattern := unixRepair
	if runtime.GOOS == "windows" {
		pattern = windowsRepair
	}
	match := pattern.FindStringSubmatch(command)
	if match == nil {
		return fmt.Errorf("repair_command %q is not quoted for this platform's shell", command)
	}
	got, err := os.Stat(match[1])
	if err != nil {
		return fmt.Errorf("repair_command names %q: %w", match[1], err)
	}
	want, err := os.Stat(binary)
	if err != nil {
		return err
	}
	if !os.SameFile(got, want) {
		return fmt.Errorf("repair_command runs %q, not the running executable %q", match[1], binary)
	}
	return nil
}

func (w *world) setupModelReports(model, state string) error {
	available := w.setup().Get("models." + model + ".available")
	if !available.Exists() || available.Bool() != (state == "available") {
		return fmt.Errorf("models.%s.available = %s, want %s:\n%s", model, available.Raw, state, w.setup().Raw)
	}
	if state == "unavailable" && w.setup().Get("models."+model+".reason").String() == "" {
		return fmt.Errorf("models.%s is unavailable without a reason:\n%s", model, w.setup().Raw)
	}
	return nil
}

func (w *world) resultKeepsGoMetrics() error {
	structured := gjson.Get(w.stdout, "result.structuredContent")
	metrics := structured.Get("document")
	if !metrics.Exists() {
		metrics = structured.Get("sections.0.section")
	}
	for _, key := range []string{"mean_sentence_length", "max_sentence_length", "paragraph_length", "mtld", "nominalization_density"} {
		if !metrics.Get(key).Exists() {
			return fmt.Errorf("the Go metric %s is missing:\n%s", key, w.stdout)
		}
	}
	return nil
}

func (w *world) everyMetricAvailable() error {
	document := gjson.Get(w.stdout, "result.structuredContent.document")
	if !document.Exists() {
		return fmt.Errorf("the result has no document:\n%s", w.stdout)
	}
	var unavailable []string
	var walk func(path string, node gjson.Result)
	walk = func(path string, node gjson.Result) {
		if node.IsObject() {
			if node.Get("status").String() == "unavailable" {
				unavailable = append(unavailable, path+": "+node.Get("reason").String())
			}
			node.ForEach(func(key, value gjson.Result) bool {
				walk(path+"."+key.String(), value)
				return true
			})
		}
	}
	walk("document", document)
	if len(unavailable) > 0 {
		return fmt.Errorf("unavailable metrics:\n%s", strings.Join(unavailable, "\n"))
	}
	return nil
}

// --- install state ---

func (w *world) readInstallState() (gjson.Result, error) {
	data, err := os.ReadFile(filepath.Join(w.sidecarRoot(), "install-state.json"))
	if err != nil {
		return gjson.Result{}, err
	}
	return gjson.ParseBytes(data), nil
}

func (w *world) installStateIs(want string) error {
	state, err := w.readInstallState()
	if err != nil {
		return fmt.Errorf("the install state: %w", err)
	}
	if got := state.Get("outcome").String(); got != want {
		return fmt.Errorf("install state outcome = %q, want %q:\n%s", got, want, state.Raw)
	}
	return nil
}

func (w *world) installStateWithin(seconds int, want string) error {
	deadline := time.Now().Add(time.Duration(seconds) * time.Second)
	for {
		err := w.installStateIs(want)
		if err == nil || time.Now().After(deadline) {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (w *world) installStateAbsent() error {
	if _, err := os.Stat(filepath.Join(w.sidecarRoot(), "install-state.json")); err == nil {
		return errors.New("the install state file exists")
	}
	return nil
}

func (w *world) managedInterpreter(state string) error {
	python := venvPython(filepath.Join(w.sidecarRoot(), "sidecar"))
	_, err := os.Stat(python)
	if (err == nil) != (state == "exists") {
		return fmt.Errorf("the managed interpreter %s: stat error %v, want it to be %s", python, err, state)
	}
	return nil
}

// runRepairInShell runs the command the result supplied, as a user would paste
// it into a POSIX shell, in the environment the server ran in.
func (w *world) runRepairInShell() error {
	command := w.setup().Get("repair_command").String()
	if command == "" {
		return fmt.Errorf("the last result supplied no repair command:\n%s", w.stdout)
	}
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = w.work
	cmd.Env = w.mcpEnv()
	var stdout, stderr syncBuffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	w.stdout, w.stderr, w.exitCode = stdout.String(), stderr.String(), 0
	var exit *exec.ExitError
	switch {
	case errors.As(err, &exit):
		w.exitCode = exit.ExitCode()
	case err != nil:
		return err
	}
	return nil
}

func (w *world) stderrMentionsOnce(text string) error {
	if got := strings.Count(w.stderr, text); got != 1 {
		return fmt.Errorf("stderr mentions %q %d times, want once:\n%s", text, got, w.stderr)
	}
	return nil
}
