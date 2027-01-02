package skills_test

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/sesame-street-reader/cmd"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
)

const writer = "cognitive-load-writer"

func readSkillFile(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.FromSlash(rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// registeredTools lists the tools a host sees, from the live server.
func registeredTools(t *testing.T) []string {
	t.Helper()
	dir := t.TempDir()
	server := mcpserver.New(mcpserver.Config{Version: "test", Env: hostenv.New(dir, nil), StartDir: dir})
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	serverEnd, clientEnd := mcp.NewInMemoryTransports()
	serverSession, err := server.MCP().Connect(ctx, serverEnd, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = serverSession.Close() }()
	client := mcp.NewClient(&mcp.Implementation{Name: "drift-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, clientEnd, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()
	var names []string
	for tool, err := range session.Tools(ctx, nil) {
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	return names
}

// measurementTools are the five tools the writer front matter names. Typed from
// decision 8 and the ticket, not from the server.
var measurementTools = []string{"list_target_values", "list_vocabulary_sets", "measure_document", "measure_sections", "update_target_values"}

var toolCell = regexp.MustCompile("^\\|\\s*`([^`]+)`\\s*\\|")

// toolsNamed returns the first-column names of the "Tools" table of the MCP
// reference.
func toolsNamed(md string) []string {
	var names []string
	inTools := false
	for _, line := range strings.Split(md, "\n") {
		switch {
		case strings.HasPrefix(line, "## "):
			inTools = strings.TrimSpace(strings.TrimPrefix(line, "## ")) == "Tools"
		case inTools:
			if match := toolCell.FindStringSubmatch(line); match != nil {
				names = append(names, match[1])
			}
		}
	}
	sort.Strings(names)
	return names
}

// checkMCPReference reports every way the MCP reference drifts from the tools
// the server registers.
func checkMCPReference(md string, registered []string) []string {
	var problems []string
	named := map[string]bool{}
	for _, name := range toolsNamed(md) {
		named[name] = true
	}
	have := map[string]bool{}
	for _, name := range registered {
		have[name] = true
		if !named[name] {
			problems = append(problems, "omits the registered tool "+name)
		}
	}
	for name := range named {
		if !have[name] {
			problems = append(problems, "names the unregistered tool "+name)
		}
	}
	sort.Strings(problems)
	return problems
}

var commandMention = regexp.MustCompile(`sesame-street-reader((?: +[a-z][a-z-]*)+)`)

// commandsNamed returns each command path the Markdown writes after the binary
// name, such as "preferences set". A word that follows a command with no
// subcommands is a positional argument and ends the path. problems lists
// every word that names no registered command.
func commandsNamed(md string, root *cobra.Command) (paths, problems []string) {
	seen := map[string]bool{}
	for _, match := range commandMention.FindAllStringSubmatch(md, -1) {
		current := root
		var path []string
		for _, word := range strings.Fields(match[1]) {
			var next *cobra.Command
			for _, child := range current.Commands() {
				if child.Name() == word {
					next = child
				}
			}
			if next == nil {
				if len(current.Commands()) > 0 {
					problems = append(problems, "names the unregistered command: "+strings.Join(append([]string{root.Name()}, append(path, word)...), " "))
				}
				break
			}
			current = next
			path = append(path, word)
		}
		if joined := strings.Join(path, " "); joined != "" && !seen[joined] {
			seen[joined] = true
			paths = append(paths, joined)
		}
	}
	sort.Strings(paths)
	sort.Strings(problems)
	return paths, problems
}

// cliCommands are the commands the CLI reference MUST cover.
var cliCommands = []string{"analyze", "cogload", "preferences init", "preferences list", "preferences set", "preferences unset", "vocabulary init", "vocabulary list"}

func checkCLIReference(md string, root *cobra.Command) []string {
	paths, problems := commandsNamed(md, root)
	named := map[string]bool{}
	for _, path := range paths {
		named[path] = true
	}
	for _, want := range cliCommands {
		if !named[want] {
			problems = append(problems, "omits the command "+want)
		}
	}
	return problems
}

// checkGapCommands reports commands the MCP reference names that Cobra does not
// register, and the two CLI-only steps it must name.
func checkGapCommands(md string, root *cobra.Command) []string {
	paths, problems := commandsNamed(md, root)
	named := map[string]bool{}
	for _, path := range paths {
		named[path] = true
	}
	for _, want := range []string{"analyze", "vocabulary init"} {
		if !named[want] {
			problems = append(problems, "omits the CLI-only command "+want)
		}
	}
	return problems
}

// frontMatterDescription returns the description of a SKILL.md.
func frontMatterDescription(md string) string {
	rest, ok := strings.CutPrefix(md, "---\n")
	if !ok {
		return ""
	}
	block, _, _ := strings.Cut(rest, "\n---\n")
	for _, line := range strings.Split(block, "\n") {
		if value, ok := strings.CutPrefix(line, "description:"); ok {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func checkFrontMatter(md string) []string {
	description := frontMatterDescription(md)
	if description == "" {
		return []string{"has no front-matter description"}
	}
	var problems []string
	for _, name := range measurementTools {
		if !strings.Contains(description, name) {
			problems = append(problems, "front matter omits "+name)
		}
	}
	if strings.Contains(description, "read_workflow") {
		problems = append(problems, "front matter names read_workflow")
	}
	return problems
}

func TestRegisteredToolsMatchWritingAndTuningWorkflows(t *testing.T) {
	want := append(append([]string(nil), measurementTools...), "await_tuning_action", "publish_tuning_try", "read_workflow", "start_tuning_session")
	sort.Strings(want)
	if got := registeredTools(t); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("registered tools = %v, want %v", got, want)
	}
}

func TestMCPReferenceNamesExactlyTheRegisteredTools(t *testing.T) {
	registered := registeredTools(t)
	real := readSkillFile(t, writer+"/references/measure-with-mcp.md")
	if problems := checkMCPReference(real, registered); len(problems) > 0 {
		t.Fatalf("measure-with-mcp.md drifted: %v", problems)
	}
	// Each direction can fail.
	row := "| `update_target_values` |"
	for _, tc := range []struct {
		name, doctored, want string
	}{
		{"a tool the server does not register", strings.Replace(real, row, "| `rewrite_document` | Rewrites it. |\n"+row, 1), "names the unregistered tool rewrite_document"},
		{"a renamed tool", strings.Replace(real, "| `measure_sections` |", "| `measure_section` |", 1), "names the unregistered tool measure_section"},
		{"a registered tool left out", dropRow(real, row), "omits the registered tool update_target_values"},
		{"read_workflow left out", dropRow(real, "| `read_workflow` |"), "omits the registered tool read_workflow"},
		{"an empty table", dropRows(real, "| `"), "omits the registered tool measure_document"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.doctored == real {
				t.Fatal("the doctored copy equals the real file")
			}
			if problems := checkMCPReference(tc.doctored, registered); !contains(problems, tc.want) {
				t.Errorf("problems = %v, want one saying %q", problems, tc.want)
			}
		})
	}
}

func TestCLIReferenceNamesOnlyRegisteredCommands(t *testing.T) {
	root := cmd.RootCommand()
	real := readSkillFile(t, writer+"/references/measure-with-cli.md")
	if problems := checkCLIReference(real, root); len(problems) > 0 {
		t.Fatalf("measure-with-cli.md drifted: %v", problems)
	}
	for _, tc := range []struct {
		name, doctored, want string
	}{
		{"an unregistered command", real + "\nRun `sesame-street-reader rewrite --json doc.md`.\n", "names the unregistered command: sesame-street-reader rewrite"},
		{"an unregistered subcommand", strings.ReplaceAll(real, "preferences set", "preferences assign"), "names the unregistered command: sesame-street-reader preferences assign"},
		{"an unregistered vocabulary subcommand", strings.ReplaceAll(real, "vocabulary init", "vocabulary create"), "names the unregistered command: sesame-street-reader vocabulary create"},
		{"a command left out", strings.ReplaceAll(real, "analyze", "examine"), "omits the command analyze"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if problems := checkCLIReference(tc.doctored, root); !contains(problems, tc.want) {
				t.Errorf("problems = %v, want one saying %q", problems, tc.want)
			}
		})
	}
}

func TestMCPReferenceGapCommandsAreRegistered(t *testing.T) {
	root := cmd.RootCommand()
	real := readSkillFile(t, writer+"/references/measure-with-mcp.md")
	if problems := checkGapCommands(real, root); len(problems) > 0 {
		t.Fatalf("measure-with-mcp.md drifted: %v", problems)
	}
	for _, tc := range []struct {
		name, doctored, want string
	}{
		{"a renamed gap command", strings.ReplaceAll(real, "vocabulary init", "vocabulary scaffold"), "names the unregistered command: sesame-street-reader vocabulary scaffold"},
		{"an unregistered setup command", strings.ReplaceAll(real, "sidecar install", "sidecar fetch"), "names the unregistered command: sesame-street-reader sidecar fetch"},
		{"a gap command left out", strings.ReplaceAll(real, "sesame-street-reader analyze", "the analyze command"), "omits the CLI-only command analyze"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if problems := checkGapCommands(tc.doctored, root); !contains(problems, tc.want) {
				t.Errorf("problems = %v, want one saying %q", problems, tc.want)
			}
		})
	}
}

func TestWriterFrontMatterNamesTheFiveToolsAndOmitsReadWorkflow(t *testing.T) {
	real := readSkillFile(t, writer+"/SKILL.md")
	if problems := checkFrontMatter(real); len(problems) > 0 {
		t.Fatalf("SKILL.md front matter: %v", problems)
	}
	description := frontMatterDescription(real)
	for _, trigger := range []string{"`sesame-street-reader`", "`cogload`", "`cogload-preferences.toml`", "`preferences init`"} {
		if !strings.Contains(description, trigger) {
			t.Errorf("the description lost the CLI trigger word %s", trigger)
		}
	}
	for _, tc := range []struct {
		name, doctored, want string
	}{
		{"a tool left out", strings.Replace(real, "update_target_values", "update_values", 1), "front matter omits update_target_values"},
		{"read_workflow named", strings.Replace(real, "and update_target_values.", "update_target_values, and read_workflow.", 1), "front matter names read_workflow"},
		{"no front matter", strings.TrimPrefix(real, "---\n"), "has no front-matter description"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if problems := checkFrontMatter(tc.doctored); !contains(problems, tc.want) {
				t.Errorf("problems = %v, want one saying %q", problems, tc.want)
			}
		})
	}
}

// Decision 21 assigns the rules to two files. The wording is the decision's.
func TestWriterFilesCarryTheirCompatibilityRules(t *testing.T) {
	entry := squash(readSkillFile(t, writer+"/SKILL.md"))
	for _, rule := range []string{
		"The connected server governs MCP calls.",
		"Keep each copy and its references tied to its origin.",
		"A denial stands on every channel.",
		"Never switch to a shell, another server, or an alternate file path to bypass a denial.",
		"Reading Markdown grants no permission and activates no skill.",
	} {
		if !strings.Contains(entry, rule) {
			t.Errorf("SKILL.md lacks the channel-neutral rule %q", rule)
		}
	}
	reference := squash(readSkillFile(t, writer+"/references/measure-with-mcp.md"))
	for _, rule := range []string{
		"Check the live tool names, input parameters and result schemas",
		"A matching name alone proves nothing.",
		"Refresh the local skill through its original installation channel.",
		"Upgrade the registered CLI or replace the bundle for missing features.",
		"Report missing CLI dependencies.",
		"Refresh discovery and the affected guidance once.",
		"Never guess parameter names or replay a write.",
		"stop only the affected step.",
		"Continue independent work.",
		"After an upgrade, reconnect and rediscover",
		"An explicit denial always stands.",
	} {
		if !strings.Contains(reference, rule) {
			t.Errorf("measure-with-mcp.md lacks the rule %q", rule)
		}
	}
}

// Server instructions carry no compatibility text and keep the approved words.
func TestInstructionsFixtureHasNoCompatibilityText(t *testing.T) {
	fixture := readSkillFile(t, "../internal/mcpserver/testdata/instructions.txt")
	decision12 := readSkillFile(t, "../docs/wayfinder/mcp-server/issues/12-tool-descriptions-draft.md")
	decision15 := readSkillFile(t, "../docs/wayfinder/mcp-server/issues/15-native-mermaid-validation.md")
	opening, guidance, found := strings.Cut(fixture, " If the user declines mermaid_validate.py")
	if !found || !strings.Contains(decision12, "\n> "+opening+"\n") || !strings.Contains(decision15, "\n> If the user declines mermaid_validate.py"+guidance+"\n") {
		t.Fatalf("the instructions fixture is not the decision 12 opening plus the decision 15 guidance:\n%s", fixture)
	}
	if mcpserver.Instructions != fixture {
		t.Errorf("Instructions differ from the approved fixture")
	}
	for _, word := range []string{"compatib", "origin", "refresh", "upgrade", "mismatch", "rediscover", "schema"} {
		if strings.Contains(strings.ToLower(fixture), word) {
			t.Errorf("the instructions carry compatibility text: %q", word)
		}
	}
}

// The approved Mermaid rule sits beside the Path A script step.
func TestDiagramGuidanceCarriesTheApprovedMermaidRule(t *testing.T) {
	const approved = "If the user declines mermaid_validate.py, use another validator only with separate approval for this diagram. If no validator is approved, use the Quick Validation Checklist in mermaid-base/SKILL.md. Report the manual check and say you skipped automated validation."
	decision := readSkillFile(t, "../docs/wayfinder/mcp-server/issues/15-native-mermaid-validation.md")
	if !strings.Contains(decision, "> "+approved+"\n") {
		t.Fatal("the approved text in this test is not decision 15's quote")
	}
	rewrites := readSkillFile(t, writer+"/references/diagram-rewrites.md")
	if !strings.Contains(rewrites, approved) {
		t.Error("diagram-rewrites.md lacks the approved Mermaid rule")
	}
	pathA, _, _ := strings.Cut(rewrites, "## 4. Path B")
	if !strings.Contains(pathA, approved) || !strings.Contains(pathA, "only when the user has approved running it") {
		t.Error("the rule is not beside the Path A script step, or the script step is not conditional on approval")
	}
	if !strings.Contains(readSkillFile(t, writer+"/SKILL.md"), approved) {
		t.Error("SKILL.md lacks the approved Mermaid rule")
	}
}

func squash(text string) string { return strings.Join(strings.Fields(text), " ") }

func contains(problems []string, want string) bool {
	for _, problem := range problems {
		if problem == want {
			return true
		}
	}
	return false
}

func dropRow(md, prefix string) string {
	var kept []string
	for _, line := range strings.Split(md, "\n") {
		if !strings.HasPrefix(line, prefix) {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// dropRows removes every line that starts with prefix inside the Tools table.
func dropRows(md, prefix string) string {
	var kept []string
	inTools := false
	for _, line := range strings.Split(md, "\n") {
		if strings.HasPrefix(line, "## ") {
			inTools = strings.TrimSpace(strings.TrimPrefix(line, "## ")) == "Tools"
		}
		if inTools && strings.HasPrefix(line, prefix) {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}
