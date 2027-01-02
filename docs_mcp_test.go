package main

// Documentation checks for the local MCP server (Work Item 16, decision 22).
//
// The five guides are the contract a new user follows. These tests hold each
// guide to its required coverage, parse every documented tool example against
// the schemas the real server advertises, run every documented launch and
// registration command in isolated temporary folders against fake hosts, and
// resolve every local link. Expected values come from the specification and
// decision text, or from the real binary. Nothing here recomputes them from
// the documents under test.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostreg/hosttest"
)

const (
	docREADME   = "README.md"
	docSetup    = "SETUP.md"
	docUsage    = "docs/usage.md"
	docGlossary = "CONTEXT.md"
	docAgents   = "AGENTS.md"
)

var mcpGuides = []string{docREADME, docSetup, docUsage, docGlossary, docAgents}

// mcpToolNames is the documented tool list, sorted in discovery order.
var mcpToolNames = []string{
	"await_tuning_action", "list_target_values", "list_vocabulary_sets", "measure_document",
	"measure_sections", "publish_tuning_try", "read_workflow", "start_tuning_session", "update_target_values",
}

var (
	binOnce sync.Once
	binPath string
	binDir  string
	binErr  error
)

func TestMain(m *testing.M) {
	code := m.Run()
	hosttest.Cleanup()
	if binDir != "" {
		_ = os.RemoveAll(binDir)
	}
	os.Exit(code)
}

// builtBinary compiles the real command once per test process.
func builtBinary(t *testing.T) string {
	t.Helper()
	binOnce.Do(func() {
		binDir, binErr = os.MkdirTemp("", "ssr-docs-bin")
		if binErr != nil {
			return
		}
		name := "sesame-street-reader"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		binPath = filepath.Join(binDir, name)
		out, err := exec.Command("go", "build", "-o", binPath, ".").CombinedOutput()
		if err != nil {
			binErr = fmt.Errorf("build the command: %v\n%s", err, out)
		}
	})
	if binErr != nil {
		t.Fatal(binErr)
	}
	return binPath
}

func readGuide(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.FromSlash(rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

// ---------------------------------------------------------------------------
// Required coverage (specification table "Document the workflow")
// ---------------------------------------------------------------------------

func TestMCPGuidesHoldRequiredCoverage(t *testing.T) {
	t.Parallel()
	cases := []struct {
		doc  string
		task string
		need []string
	}{
		{docREADME, "Choose a starting point: compare CLI, local skill and MCP, link a walkthrough and setup.", []string{
			"## Choose a channel",
			"**CLI**", "**Local skill**", "**MCP server**",
			"SETUP.md#9-connect-an-mcp-host-optional",
			"## First measurement over MCP",
			"`measure_document`",
			"docs/usage.md#mcp",
		}},
		{docSetup, "Install, verify and recover: bundles, registration, folder defaults, consent, repair.", []string{
			"## 9. Connect an MCP Host (Optional)",
			"### Choose a connection",
			"### Install an MCPB Bundle",
			"### Register in a host",
			"### Choose Folder Grants",
			"### Choose model consent",
			"### Verify the connection",
			"### Remove a registration",
			"### Repair the models",
			"sesame-street-reader_darwin_arm64.mcpb",
			"sesame-street-reader_windows_amd64.mcpb",
			"gh attestation verify",
			"unsigned",
			"upgrade",
			"sesame-street-reader mcp register --host codex",
			"--host pi",
			"--host omp",
			"codex mcp remove sesame-street-reader",
			"pi mcp remove sesame-street-reader",
			"/mcp remove sesame-street-reader --scope user",
			"--executable",
			"--read-only",
			"--writable",
			"--writable-anywhere",
			"writable_anywhere",
			"SESAME_MCP_AUTO_INSTALL",
			"SESAME_MCP_WRITABLE_ANYWHERE",
			"`ask`", "`always`", "`never`",
			"repair_command",
			"sidecar install",
			"does not prompt",
		}},
		{docUsage, "Run the workflow: six tools, paging, permissions, partial metrics, Sidecar reuse, skill mismatch.", []string{
			"## mcp",
			"### Review a draft with the six tools",
			"### Page the index and inspect Sections",
			"### Permissions and denials",
			"### Partial results",
			"### Sidecar reuse",
			"### Mismatched skill copies",
			"`measure_document`", "`measure_sections`", "`list_target_values`",
			"`list_vocabulary_sets`", "`update_target_values`", "`read_workflow`",
			"index_start", "next_index_start", "omitted_positions",
			"boundary_notices", "unavailable", "private Sidecar", "shared daemon",
			"10 minutes", "tools-only", "reconnect",
		}},
		{docGlossary, "Interpret the contracts: host, server, bundle, grant, private Sidecar vs shared daemon.", []string{
			"### MCP Host", "### MCP Server", "### MCPB Bundle", "### Folder Grant",
			"### Sidecar", "private Sidecar", "shared daemon",
			"### User Preferences", "### Project Config", "### Target Value",
		}},
		{docAgents, "Find the specs and packages.", []string{
			"docs/adr/0007-local-mcp-server.md",
			"docs/plans/mcp-server.md",
			"`internal/hostenv/`", "`internal/measure/`", "`internal/settings/`",
			"`internal/syntaxsidecar/`", "`internal/grants/`", "`internal/mcpserver/`",
			"`internal/sidecarsetup/`", "`internal/skillsext/`", "`internal/hostreg/`",
			"`skills/`", "`scripts/mcpb/`", "`packaging/macos/`",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.doc, func(t *testing.T) {
			t.Parallel()
			text := readGuide(t, tc.doc)
			for _, want := range tc.need {
				if !strings.Contains(text, want) {
					t.Errorf("%s must cover %q (%s)", tc.doc, want, tc.task)
				}
			}
		})
	}
}

func TestMCPAgentPackagesExistOnDisk(t *testing.T) {
	t.Parallel()
	text := readGuide(t, docAgents)
	for _, dir := range []string{
		"internal/hostenv", "internal/measure", "internal/settings", "internal/syntaxsidecar",
		"internal/grants", "internal/mcpserver", "internal/sidecarsetup", "internal/skillsext",
		"internal/hostreg", "skills", "scripts/mcpb", "packaging/macos",
	} {
		if info, err := os.Stat(filepath.FromSlash(dir)); err != nil || !info.IsDir() {
			t.Errorf("%s is listed as a package but is not a directory: %v", dir, err)
		}
		if !strings.Contains(text, "`"+dir+"/`") {
			t.Errorf("AGENTS.md Package Map does not list %s/", dir)
		}
	}
	for _, spec := range []string{"docs/adr/0007-local-mcp-server.md", "docs/plans/mcp-server.md"} {
		if _, err := os.Stat(filepath.FromSlash(spec)); err != nil {
			t.Errorf("listed document %s is missing: %v", spec, err)
		}
	}
}

// ---------------------------------------------------------------------------
// Markdown helpers
// ---------------------------------------------------------------------------

type fence struct {
	file string
	line int
	info string
	body string
}

func (f fence) lang() string {
	words := strings.Fields(f.info)
	if len(words) == 0 {
		return ""
	}
	return strings.ToLower(words[0])
}

func fencesOf(file, md string) []fence {
	var out []fence
	var cur *fence
	var body []string
	for i, line := range strings.Split(md, "\n") {
		trimmed := strings.TrimRight(line, "\r")
		if strings.HasPrefix(trimmed, "```") {
			if cur == nil {
				cur = &fence{file: file, line: i + 1, info: strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))}
				body = nil
			} else {
				cur.body = strings.Join(body, "\n")
				out = append(out, *cur)
				cur = nil
			}
			continue
		}
		if cur != nil {
			body = append(body, trimmed)
		}
	}
	return out
}

// shellWords splits one command line the way a POSIX shell would for the simple
// cases the guides use: double and single quotes, no expansion.
func shellWords(line string) []string {
	var words []string
	var cur strings.Builder
	inWord := false
	var quote rune
	for _, r := range line {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
			inWord = true
		case r == ' ' || r == '\t':
			if inWord {
				words = append(words, cur.String())
				cur.Reset()
				inWord = false
			}
		default:
			cur.WriteRune(r)
			inWord = true
		}
	}
	if inWord {
		words = append(words, cur.String())
	}
	return words
}

// documentedCommands returns the `sesame-street-reader mcp ...` lines in shell
// fences, as argument lists that start with "mcp".
func documentedCommands(t *testing.T) []documentedCommand {
	t.Helper()
	var out []documentedCommand
	for _, doc := range mcpGuides {
		for _, f := range fencesOf(doc, readGuide(t, doc)) {
			if l := f.lang(); l != "bash" && l != "sh" && l != "powershell" && l != "pwsh" {
				continue
			}
			for _, line := range strings.Split(f.body, "\n") {
				line = strings.TrimSpace(line)
				if !strings.HasPrefix(line, "sesame-street-reader mcp") && !strings.HasPrefix(line, "sesame-street-reader.exe mcp") {
					continue
				}
				if i := strings.Index(line, " #"); i >= 0 {
					line = strings.TrimSpace(line[:i])
				}
				words := shellWords(line)
				out = append(out, documentedCommand{doc: doc, line: line, args: words[1:]})
			}
		}
	}
	return out
}

type documentedCommand struct {
	doc  string
	line string
	args []string
}

func (c documentedCommand) isRegister() bool { return len(c.args) >= 2 && c.args[1] == "register" }

// ---------------------------------------------------------------------------
// Isolated runs
// ---------------------------------------------------------------------------

type sandbox struct {
	root    string
	project string
	env     []string
	mapped  map[string]string
}

// newSandbox builds one isolated user: home, data, config, cache and a project
// folder whose name holds a space. Nothing points at the real user's files.
func newSandbox(t *testing.T) *sandbox {
	t.Helper()
	root := t.TempDir()
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	s := &sandbox{root: root, project: filepath.Join(root, "my project"), mapped: map[string]string{}}
	home := filepath.Join(root, "home")
	for _, dir := range []string{s.project, home} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	s.env = []string{
		"HOME=" + home,
		"USERPROFILE=" + home,
		"XDG_DATA_HOME=" + filepath.Join(root, "data"),
		"XDG_CONFIG_HOME=" + filepath.Join(root, "config"),
		"XDG_CACHE_HOME=" + filepath.Join(root, "cache"),
		"XDG_RUNTIME_DIR=",
		"LOCALAPPDATA=" + filepath.Join(root, "data"),
		"APPDATA=" + filepath.Join(root, "config"),
		"SESAME_MCP_AUTO_INSTALL=never",
		"SESAME_SIDECAR_NO_DAEMON=1",
		"SYSTEMROOT=" + os.Getenv("SYSTEMROOT"),
	}
	return s
}

// folder maps a documented absolute path such as "/Team Docs" to a real
// temporary folder that keeps the same base name, spaces included.
func (s *sandbox) folder(t *testing.T, documented string) string {
	t.Helper()
	if got, ok := s.mapped[documented]; ok {
		return got
	}
	base := documented[strings.LastIndexAny(documented, `/\`)+1:]
	dir := filepath.Join(s.root, "folders", fmt.Sprint(len(s.mapped)), base)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	s.mapped[documented] = dir
	return dir
}

// mapArgs swaps each documented absolute folder for a temporary one.
var windowsDrivePath = regexp.MustCompile(`^[A-Za-z]:\\`)

func (s *sandbox) mapArgs(t *testing.T, args []string) []string {
	t.Helper()
	out := make([]string, len(args))
	for i, a := range args {
		if strings.HasPrefix(a, "/") || windowsDrivePath.MatchString(a) {
			a = s.folder(t, a)
		}
		out[i] = a
	}
	return out
}

func (s *sandbox) command(bin string, args ...string) *exec.Cmd {
	cmd := exec.Command(bin, args...)
	cmd.Dir = s.project
	cmd.Env = append(os.Environ()[:0:0], s.env...)
	return cmd
}

func (s *sandbox) connect(t *testing.T, args []string) *mcp.ClientSession {
	t.Helper()
	bin := builtBinary(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	t.Cleanup(cancel)
	client := mcp.NewClient(&mcp.Implementation{Name: "docs-check", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: s.command(bin, append([]string{"mcp"}, args...)...), TerminateDuration: 5 * time.Second}, nil)
	if err != nil {
		t.Fatalf("connect to `mcp %s`: %v", strings.Join(args, " "), err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func toolNames(t *testing.T, session *mcp.ClientSession) []string {
	t.Helper()
	var names []string
	for tool, err := range session.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	return names
}

// ---------------------------------------------------------------------------
// Tool examples parse against the advertised schemas
// ---------------------------------------------------------------------------

type toolExample struct {
	file string
	line int
	name string
	args map[string]any
}

func documentedToolExamples(t *testing.T) []toolExample {
	t.Helper()
	var out []toolExample
	for _, doc := range mcpGuides {
		examples, errs := toolExamplesIn(doc, readGuide(t, doc))
		for _, err := range errs {
			t.Error(err)
		}
		out = append(out, examples...)
	}
	return out
}

// toolExamplesIn returns the tool-call examples in the json fences of one
// guide. A fence that is not valid JSON, or that names a tool call but cannot
// be read as one, is an error: a broken example must not drop out silently.
// Valid JSON with neither "name" nor "arguments" is a settings snippet.
func toolExamplesIn(file, md string) ([]toolExample, []error) {
	var out []toolExample
	var errs []error
	for _, f := range fencesOf(file, md) {
		if f.lang() != "json" {
			continue
		}
		var generic map[string]json.RawMessage
		if err := json.Unmarshal([]byte(f.body), &generic); err != nil {
			errs = append(errs, fmt.Errorf("%s:%d json example is not a valid JSON object: %v", file, f.line, err))
			continue
		}
		_, hasName := generic["name"]
		_, hasArgs := generic["arguments"]
		if !hasName && !hasArgs {
			continue
		}
		var call struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal([]byte(f.body), &call); err != nil || call.Name == "" {
			errs = append(errs, fmt.Errorf("%s:%d tool-call example cannot be read (err=%v, name=%q)", file, f.line, err, call.Name))
			continue
		}
		if call.Arguments == nil {
			call.Arguments = map[string]any{}
		}
		out = append(out, toolExample{file: file, line: f.line, name: call.Name, args: call.Arguments})
	}
	return out, errs
}

func TestMCPToolExampleExtractorFailsOnMalformedExamples(t *testing.T) {
	fence := func(body string) string { return "```json\n" + body + "\n```\n" }
	for name, body := range map[string]string{
		"trailing comma":          `{"name": "measure_document", "arguments": {"path": "/a",}}`,
		"unterminated":            `{"name": "measure_document", "arguments": {"path": "/a"}`,
		"arguments not an object": `{"name": "measure_document", "arguments": "path"}`,
		"name not a string":       `{"name": 7, "arguments": {}}`,
		"empty name":              `{"name": "", "arguments": {}}`,
		"arguments only":          `{"arguments": {"path": "/a"}}`,
	} {
		if _, errs := toolExamplesIn("x.md", fence(body)); len(errs) == 0 {
			t.Errorf("%s: a malformed example was accepted", name)
		}
	}
	good, errs := toolExamplesIn("x.md", fence(`{"name": "measure_document", "arguments": {"path": "/a"}}`)+fence(`{"mcpServers": {}}`))
	if len(errs) != 0 || len(good) != 1 {
		t.Errorf("good = %v, errs = %v, want one example and no errors", good, errs)
	}
}

func resolveSchema(t *testing.T, raw any) *jsonschema.Resolved {
	t.Helper()
	data, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatalf("parse advertised schema: %v", err)
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		t.Fatalf("resolve advertised schema: %v", err)
	}
	return resolved
}

func TestMCPDocumentedToolExamplesParseAgainstDiscoverySchemas(t *testing.T) {
	sb := newSandbox(t)
	session := sb.connect(t, nil)

	schemas := map[string]*jsonschema.Resolved{}
	for tool, err := range session.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		schemas[tool.Name] = resolveSchema(t, tool.InputSchema)
	}
	if got := len(schemas); got != len(mcpToolNames) {
		t.Fatalf("discovery advertises %d tools, the specification lists %d", got, len(mcpToolNames))
	}

	// The harness must be able to fail: a wrong type and an unknown field.
	if err := schemas["measure_document"].Validate(map[string]any{"path": 7}); err == nil {
		t.Fatal("schema check accepted a numeric path")
	}
	if err := schemas["list_target_values"].Validate(map[string]any{"path": "/x", "extra": true}); err == nil {
		t.Fatal("schema check accepted an unknown field")
	}

	examples := documentedToolExamples(t)
	covered := map[string]bool{}
	for _, ex := range examples {
		schema, ok := schemas[ex.name]
		if !ok {
			t.Errorf("%s:%d documents tool %q, which discovery does not advertise", ex.file, ex.line, ex.name)
			continue
		}
		covered[ex.name] = true
		if err := schema.Validate(ex.args); err != nil {
			t.Errorf("%s:%d example for %s does not parse against its schema: %v", ex.file, ex.line, ex.name, err)
		}
	}
	for _, name := range mcpToolNames {
		if !covered[name] {
			t.Errorf("no documented example calls %s", name)
		}
	}
}

// notTools are backticked names that start like a tool but are a metric key or
// a bundle setting.
var notTools = map[string]bool{"list_as_prose": true, "read_only": true}

// toolMention finds a backticked snake_case token that starts like a tool name.
var toolMention = regexp.MustCompile("`((?:measure|list|update|read|start)_[a-z_]+)`")

func TestMCPDocumentedToolAndFlagNamesMatchDiscoveryAndHelp(t *testing.T) {
	sb := newSandbox(t)
	session := sb.connect(t, nil)
	advertised := toolNames(t, session)
	if strings.Join(advertised, ",") != strings.Join(mcpToolNames, ",") {
		t.Fatalf("discovery advertises %v, the specification lists %v", advertised, mcpToolNames)
	}
	known := map[string]bool{}
	for _, name := range advertised {
		known[name] = true
	}
	for _, doc := range mcpGuides {
		for _, m := range toolMention.FindAllStringSubmatch(readGuide(t, doc), -1) {
			if !known[m[1]] && !notTools[m[1]] {
				t.Errorf("%s names %q, which is not an advertised tool", doc, m[1])
			}
		}
	}

	// Parameter names in the usage guide come from the advertised schemas.
	usage := readGuide(t, docUsage)
	for tool, err := range session.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		props, _ := tool.InputSchema.(map[string]any)["properties"].(map[string]any)
		for param := range props {
			if !strings.Contains(usage, param) {
				t.Errorf("%s guide never mentions %s parameter %q", docUsage, tool.Name, param)
			}
		}
	}

	// Flags: every flag in a documented mcp command appears in the matching help,
	// and every flag in the help is documented in the setup guide.
	bin := builtBinary(t)
	help := func(args ...string) string {
		out, err := sb.command(bin, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	mcpHelp := help("mcp", "--help")
	regHelp := help("mcp", "register", "--help")
	for _, cmd := range documentedCommands(t) {
		text := mcpHelp
		if cmd.isRegister() {
			text = regHelp
		}
		for _, a := range cmd.args {
			if strings.HasPrefix(a, "--") && !strings.Contains(text, a) {
				t.Errorf("%s: documented flag %s is missing from the command help (%s)", cmd.doc, a, cmd.line)
			}
		}
	}
	flagRe := regexp.MustCompile(`(?m)^\s+(--[a-z-]+)`)
	setup := readGuide(t, docSetup)
	for _, m := range flagRe.FindAllStringSubmatch(mcpHelp+regHelp, -1) {
		if !strings.Contains(setup, m[1]) {
			t.Errorf("help lists %s but %s never documents it", m[1], docSetup)
		}
	}
	for _, want := range []string{"SESAME_MCP_AUTO_INSTALL", "SESAME_MCP_WRITABLE_ANYWHERE"} {
		if !strings.Contains(mcpHelp, want) || !strings.Contains(setup, want) {
			t.Errorf("%s must appear in both the help and the setup guide", want)
		}
	}
}

// ---------------------------------------------------------------------------
// Launch and registration examples
// ---------------------------------------------------------------------------

func TestMCPDocumentedLaunchExamplesRunInIsolatedFolders(t *testing.T) {
	var launches []documentedCommand
	for _, c := range documentedCommands(t) {
		if !c.isRegister() {
			launches = append(launches, c)
		}
	}
	if len(launches) < 4 {
		t.Fatalf("the guides hold %d direct launch examples, want at least 4 (neither, read-only, writable, both)", len(launches))
	}
	var withSpace, withExe bool
	for i, c := range launches {
		withSpace = withSpace || strings.Contains(c.line, `"/`) && strings.Contains(c.line, " ")
		withExe = withExe || strings.HasPrefix(c.line, "sesame-street-reader.exe mcp")
		t.Run(fmt.Sprintf("%d %s", i, c.line), func(t *testing.T) {
			sb := newSandbox(t)
			args := sb.mapArgs(t, c.args)
			session := sb.connect(t, args[1:])
			if got := toolNames(t, session); strings.Join(got, ",") != strings.Join(mcpToolNames, ",") {
				t.Fatalf("launch advertises %v", got)
			}
			// A measurement runs without models: Go metrics answer, the models report why not.
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
				Name:      "measure_document",
				Arguments: map[string]any{"text": "A short check. It has two sentences."},
			})
			if err != nil || res.IsError {
				t.Fatalf("measure_document failed: %v %+v", err, res)
			}
		})
	}
	if !withSpace {
		t.Error("no documented launch example keeps a folder name with a space as one argument")
	}
	if !withExe {
		t.Error("no documented PowerShell launch example uses sesame-street-reader.exe")
	}
}

func TestMCPDocumentedRegistrationExamplesRunAgainstFakeHosts(t *testing.T) {
	var registers []documentedCommand
	hosts := map[string]bool{}
	for _, c := range documentedCommands(t) {
		if c.isRegister() {
			registers = append(registers, c)
			for i, a := range c.args {
				if a == "--host" && i+1 < len(c.args) {
					hosts[c.args[i+1]] = true
				}
			}
		}
	}
	for _, host := range []string{"codex", "pi", "omp"} {
		if !hosts[host] {
			t.Errorf("no documented registration example uses --host %s", host)
		}
	}
	for i, c := range registers {
		t.Run(fmt.Sprintf("%d %s", i, c.line), func(t *testing.T) {
			sb := newSandbox(t)
			bin := builtBinary(t)
			fakeBin := filepath.Join(sb.root, "hosts")
			for _, host := range []string{"codex", "pi"} {
				if _, err := hosttest.Install(fakeBin, host); err != nil {
					t.Fatal(err)
				}
			}
			log := filepath.Join(sb.root, "fakehost.log")
			sb.env = append(sb.env, "PATH="+fakeBin, "FAKEHOST_LOG="+log)
			args := sb.mapArgs(t, c.args)
			args = append(args, "--executable", bin)
			cmd := sb.command(bin, args...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("registration failed: %v\nstderr: %s", err, stderr.String())
			}
			host := ""
			for j, a := range args {
				if a == "--host" {
					host = args[j+1]
				}
			}
			if host == "omp" {
				var frag struct {
					Servers map[string]struct {
						Command string   `json:"command"`
						Args    []string `json:"args"`
						Env     map[string]string
					} `json:"mcpServers"`
				}
				if err := json.Unmarshal(stdout.Bytes(), &frag); err != nil {
					t.Fatalf("stdout is not one JSON object: %v\n%s", err, stdout.String())
				}
				entry, ok := frag.Servers["sesame-street-reader"]
				if !ok || entry.Command != bin || len(entry.Args) == 0 || entry.Args[0] != "mcp" {
					t.Fatalf("fragment does not hold the server entry: %+v", frag)
				}
				return
			}
			data, err := os.ReadFile(log)
			if err != nil {
				t.Fatalf("the fake %s was never called: %v", host, err)
			}
			if !strings.Contains(string(data), `"mcp","add","sesame-street-reader"`) {
				t.Fatalf("no `%s mcp add sesame-street-reader` call recorded:\n%s", host, data)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Failure messages the guides quote
// ---------------------------------------------------------------------------

func TestMCPGuidesQuoteTheServersRealFailureMessages(t *testing.T) {
	setup := readGuide(t, docSetup)
	usage := readGuide(t, docUsage)

	t.Run("rejected grant", func(t *testing.T) {
		sb := newSandbox(t)
		cmd := sb.command(builtBinary(t), "mcp", "--read-only", "relative")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		err := cmd.Run()
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 2 {
			t.Fatalf("a relative grant must exit 2, got %v", err)
		}
		line := strings.TrimSpace(stderr.String())
		if !strings.Contains(setup, line) {
			t.Errorf("%s must quote the rejected-grant message %q", docSetup, line)
		}
	})

	t.Run("missing models", func(t *testing.T) {
		sb := newSandbox(t)
		session := sb.connect(t, nil)
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name: "measure_document", Arguments: map[string]any{"text": "A short check."},
		})
		if err != nil || res.IsError {
			t.Fatalf("missing models must not be an error: %v %+v", err, res)
		}
		body, _ := res.StructuredContent.(map[string]any)
		setupBlock, _ := body["setup"].(map[string]any)
		stage, _ := setupBlock["stage"].(string)
		repair, _ := setupBlock["repair_command"].(string)
		if stage != "not_installed" || !strings.Contains(repair, "sidecar install --dir") {
			t.Fatalf("unexpected setup block: %v", setupBlock)
		}
		for _, doc := range []string{setup, usage} {
			if !strings.Contains(doc, stage) {
				t.Errorf("guide must name the %q stage", stage)
			}
		}
		if !strings.Contains(setup, "sidecar install --dir") {
			t.Errorf("%s must show the repair command with --dir", docSetup)
		}
		if reason, _ := setupBlock["reason"].(string); !strings.Contains(setup, reason) {
			t.Errorf("%s must quote the reason %q", docSetup, reason)
		}
	})

	t.Run("denied project edit and limited search", func(t *testing.T) {
		sb := newSandbox(t)
		readable := sb.folder(t, "/Team Docs")
		session := sb.connect(t, []string{"--read-only", readable})
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name: "update_target_values",
			Arguments: map[string]any{
				"scope": "project", "directory": readable, "set": map[string]any{"max_sentence_length": 20},
			},
		})
		if err != nil || !res.IsError {
			t.Fatalf("a project edit in a read-only folder must be denied: %v %+v", err, res)
		}
		text := res.Content[0].(*mcp.TextContent).Text
		first := text[:strings.Index(text, ".")+1]
		if !strings.Contains(usage, first) {
			t.Errorf("%s must quote the denial %q", docUsage, first)
		}
		if !strings.Contains(usage, "Nothing was written.") {
			t.Errorf("%s must say that a denial writes nothing", docUsage)
		}

		res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
			Name: "list_target_values", Arguments: map[string]any{"path": readable},
		})
		if err != nil || res.IsError {
			t.Fatalf("list_target_values failed: %v %+v", err, res)
		}
		body, _ := res.StructuredContent.(map[string]any)
		notices, _ := body["boundary_notices"].(map[string]any)
		note, _ := notices["preferences"].(string)
		if !strings.Contains(note, "The Project Config search stopped at") {
			t.Fatalf("expected a boundary notice, got %v", body)
		}
		if !strings.Contains(usage, "The Project Config search stopped at") {
			t.Errorf("%s must quote the boundary notice", docUsage)
		}
	})
}

// ---------------------------------------------------------------------------
// Glossary mirrors and local links
// ---------------------------------------------------------------------------

func TestMCPGlossaryMirrorsStayByteIdentical(t *testing.T) {
	t.Parallel()
	canon, err := os.ReadFile(docGlossary)
	if err != nil {
		t.Fatal(err)
	}
	for _, mirror := range []string{
		"skills/cognitive-load-writer/references/glossary.md",
		".agents/skills/cognitive-load-writer/references/glossary.md",
	} {
		got, err := os.ReadFile(filepath.FromSlash(mirror))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(canon, got) {
			t.Errorf("%s differs from %s; copy the glossary to every mirror together", mirror, docGlossary)
		}
	}
}

var (
	linkRe  = regexp.MustCompile(`\[[^\]]*\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	srcRe   = regexp.MustCompile(`src="([^"]+)"`)
	inlineC = regexp.MustCompile("`[^`]*`")
)

func stripFences(md string) string {
	var out []string
	in := false
	for _, line := range strings.Split(md, "\n") {
		if strings.HasPrefix(line, "```") {
			in = !in
			continue
		}
		if !in {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

// anchors returns the GitHub heading slugs of a Markdown file.
func anchors(md string) map[string]bool {
	slugs := map[string]bool{}
	seen := map[string]int{}
	for _, line := range strings.Split(stripFences(md), "\n") {
		if !strings.HasPrefix(line, "#") {
			continue
		}
		text := strings.TrimSpace(strings.TrimLeft(line, "#"))
		text = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`).ReplaceAllString(text, "$1")
		text = strings.NewReplacer("`", "", "*", "").Replace(text)
		var b strings.Builder
		for _, r := range strings.ToLower(text) {
			switch {
			case r == ' ' || r == '-':
				b.WriteRune('-')
			case r == '_' || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || r > 127 && isLetter(r):
				b.WriteRune(r)
			}
		}
		slug := b.String()
		if n := seen[slug]; n > 0 {
			slugs[fmt.Sprintf("%s-%d", slug, n)] = true
		} else {
			slugs[slug] = true
		}
		seen[slug]++
	}
	return slugs
}

func isLetter(r rune) bool {
	return r != '–' && r != '—' && r != '…' && r != '→' && r != '’' && r != '“' && r != '”'
}

func TestMCPGuideLocalLinksResolve(t *testing.T) {
	t.Parallel()
	for _, doc := range mcpGuides {
		t.Run(doc, func(t *testing.T) {
			t.Parallel()
			text := readGuide(t, doc)
			prose := inlineC.ReplaceAllString(stripFences(text), "")
			var targets []string
			for _, m := range linkRe.FindAllStringSubmatch(prose, -1) {
				targets = append(targets, m[1])
			}
			for _, m := range srcRe.FindAllStringSubmatch(prose, -1) {
				targets = append(targets, m[1])
			}
			dir := filepath.Dir(filepath.FromSlash(doc))
			for _, target := range targets {
				if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
					continue
				}
				path, anchor, _ := strings.Cut(target, "#")
				file := filepath.FromSlash(doc)
				if path != "" {
					file = filepath.Join(dir, filepath.FromSlash(path))
				}
				info, err := os.Stat(file)
				if err != nil {
					t.Errorf("%s links to %s, which does not exist", doc, target)
					continue
				}
				if anchor == "" || info.IsDir() || !strings.HasSuffix(file, ".md") {
					continue
				}
				data, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				if !anchors(string(data))[anchor] {
					t.Errorf("%s links to %s, but %s has no heading with that anchor", doc, target, filepath.ToSlash(file))
				}
			}
		})
	}
}
