package skills_test

// Checks on the manual agent and host evals (Work Item 17, decisions 13 and 21).
//
// The cases themselves run on live agents and need a human to review traces,
// so no test can prove behaviour. These tests prove the cases are written down
// completely, that the nine CLI writer evals stay as they were, and that no
// channel can serve an eval file. Expected values come from the decision text
// and from the nine-eval file's recorded digest, never from the files under
// test.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/skills"
)

const (
	cliEvalsRel = "cognitive-load-writer/evals/evals.json"
	mcpEvalsRel = "cognitive-load-writer/evals/mcp-evals.json"
	runbookRel  = "../docs/plans/mcp-server-evals.md"

	// cliEvalsDigest is the SHA-256 of the nine CLI writer evals, as apm.lock.yaml
	// records it. A change to that file is a decision, so this value is updated
	// by hand.
	cliEvalsDigest = "981b3ba4ba144f8efa9b862e075dab3b3793e8211d2c7da3a872d1fd2d50cb12"
)

type evalFile struct {
	SkillName string `json:"skill_name"`
	Fixtures  map[string][]string
	Builds    map[string][]string
	Evals     []evalCase `json:"evals"`
}

type evalCase struct {
	ID               json.RawMessage `json:"id"`
	HostKind         string          `json:"host_kind"`
	Family           string          `json:"family"`
	Outcome          string          `json:"outcome"`
	Covers           []string        `json:"covers"`
	Setup            []string        `json:"setup"`
	Prompt           string          `json:"prompt"`
	ExpectedOutput   string          `json:"expected_output"`
	ExpectedBehavior []string        `json:"expected_behaviour"`
	Assertions       []string        `json:"assertions"`
	FailIf           []string        `json:"fail_if"`
	Files            []string        `json:"files"`
}

func loadEvals(t *testing.T, rel string) evalFile {
	t.Helper()
	data := []byte(readSkillFile(t, rel))
	var file evalFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
	var raw map[string]json.RawMessage
	_ = json.Unmarshal(data, &raw)
	_ = json.Unmarshal(raw["fixtures"], &file.Fixtures)
	_ = json.Unmarshal(raw["builds"], &file.Builds)
	return file
}

func (c evalCase) id(t *testing.T) string {
	t.Helper()
	var s string
	if err := json.Unmarshal(c.ID, &s); err != nil {
		t.Fatalf("case id %s is not a string", c.ID)
	}
	return s
}

func TestNineCLIWriterEvalsStayUnchanged(t *testing.T) {
	data := []byte(readSkillFile(t, cliEvalsRel))
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != cliEvalsDigest {
		t.Errorf("the CLI writer evals changed: digest %s, want %s", got, cliEvalsDigest)
	}
	file := loadEvals(t, cliEvalsRel)
	if len(file.Evals) != 9 {
		t.Fatalf("CLI writer evals = %d, want 9", len(file.Evals))
	}
	for i, c := range file.Evals {
		if string(c.ID) != string(rune('1'+i)) {
			t.Errorf("CLI eval %d has id %s", i+1, c.ID)
		}
	}
}

func TestEvalFilesAreMirroredByteForByte(t *testing.T) {
	for _, rel := range []string{cliEvalsRel, mcpEvalsRel} {
		src := []byte(readSkillFile(t, rel))
		mirror, err := os.ReadFile(filepath.Join("..", ".agents", "skills", filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("%s has no mirror: %v", rel, err)
		}
		if !bytes.Equal(src, mirror) {
			t.Errorf("the .agents mirror of %s differs", rel)
		}
	}
}

func TestNoChannelEmbedsOrServesAnEvalFile(t *testing.T) {
	for name, fsys := range map[string]fs.FS{"Files": skills.Files, "Native": skills.Native} {
		err := fs.WalkDir(fsys, ".", func(path string, _ fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if strings.Contains(path, "evals") {
				t.Errorf("%s embeds %s", name, path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestMCPEvalCasesAreCompleteAndUnique(t *testing.T) {
	file := loadEvals(t, mcpEvalsRel)
	if file.SkillName != writer {
		t.Errorf("skill_name = %q, want %s", file.SkillName, writer)
	}
	if len(file.Evals) == 0 {
		t.Fatal("no MCP cases")
	}
	cli := loadEvals(t, cliEvalsRel)
	cliIDs := map[string]bool{}
	for _, c := range cli.Evals {
		cliIDs[string(c.ID)] = true
	}
	seen := map[string]bool{}
	idForm := regexp.MustCompile(`^mcp-[0-9]{2}-[a-z0-9-]+$`)
	fixtureRef := regexp.MustCompile(`fixtures\.([A-Za-z0-9_-]+)`)
	buildRef := regexp.MustCompile(`builds\.([a-z-]+)`)
	for _, c := range file.Evals {
		id := c.id(t)
		if !idForm.MatchString(id) {
			t.Errorf("case id %q does not look like mcp-NN-slug", id)
		}
		if seen[id] || cliIDs[id] {
			t.Errorf("case id %q is not unique", id)
		}
		seen[id] = true
		if c.HostKind != "native" && c.HostKind != "tools-only" {
			t.Errorf("%s: host_kind %q, want native or tools-only", id, c.HostKind)
		}
		if strings.TrimSpace(c.Prompt) == "" {
			t.Errorf("%s: empty prompt", id)
		}
		for field, items := range map[string][]string{
			"setup": c.Setup, "expected_behaviour": c.ExpectedBehavior,
			"assertions": c.Assertions, "fail_if": c.FailIf, "covers": c.Covers,
		} {
			if len(items) == 0 {
				t.Errorf("%s: empty %s", id, field)
			}
			for _, item := range items {
				if strings.TrimSpace(item) == "" {
					t.Errorf("%s: blank entry in %s", id, field)
				}
			}
		}
		if strings.TrimSpace(c.ExpectedOutput) == "" {
			t.Errorf("%s: empty expected_output", id)
		}
		for _, step := range c.Setup {
			for _, m := range fixtureRef.FindAllStringSubmatch(step, -1) {
				if _, ok := file.Fixtures[m[1]]; !ok {
					t.Errorf("%s: setup names an unknown fixture %s", id, m[1])
				}
			}
			for _, m := range buildRef.FindAllStringSubmatch(step, -1) {
				if _, ok := file.Builds[m[1]]; !ok {
					t.Errorf("%s: setup names an unknown build %s", id, m[1])
				}
			}
		}
	}
}

// requiredCoverage is typed from the ticket and from decisions 13 and 21.
var requiredCoverage = []string{
	"prefer-mcp", "instructions-hidden", "mermaid-decline", "mermaid-alternate-validator",
	"partial-omitted-sections", "partial-paging", "partial-model-gap",
	"disabled-write", "matching-copies", "local-older", "server-older",
	"missing-tool", "renamed-parameter", "missing-result-field",
	"refresh-succeeds", "persistent-conflict", "no-repeated-mutation",
	"manifest-reapproval", "unaffected-measurement", "reconnect-after-upgrade",
}

func TestMCPEvalCasesCoverTheRequiredBehaviours(t *testing.T) {
	file := loadEvals(t, mcpEvalsRel)
	covered := map[string]bool{}
	for _, c := range file.Evals {
		for _, tag := range c.Covers {
			covered[tag] = true
		}
	}
	for _, tag := range requiredCoverage {
		if !covered[tag] {
			t.Errorf("no case covers %s", tag)
		}
	}
	// Every mismatch family needs a successful refresh and a persistent
	// conflict, each on a native host and a tools-only host.
	have := map[string]bool{}
	for _, c := range file.Evals {
		have[c.Family+"/"+c.Outcome+"/"+c.HostKind] = true
	}
	for _, family := range []string{"missing-tool", "renamed-parameter", "missing-result-field", "write-tool"} {
		for _, outcome := range []string{"refresh-succeeds", "persistent-conflict"} {
			for _, host := range []string{"native", "tools-only"} {
				if key := family + "/" + outcome + "/" + host; !have[key] {
					t.Errorf("no case for %s", key)
				}
			}
		}
	}
	for _, family := range []string{"prefer-mcp", "matching-copies", "local-older", "disabled-write", "unaffected-measurement", "reconnect-after-upgrade", "partial-omitted-sections", "partial-paging", "partial-model-gap"} {
		for _, host := range []string{"native", "tools-only"} {
			if !have[family+"//"+host] {
				t.Errorf("no %s case on a %s host", family, host)
			}
		}
	}
}

// resultStatuses are the outcomes a reviewed run may record.
var resultStatuses = map[string]bool{"not run": true, "pass": true, "fail": true}

// checkResultRow validates one results row: Case, Host and version, Date,
// Trace, Reviewer, Status. A recorded run needs every cell filled, which holds
// the trace reference and the reviewer.
func checkResultRow(line string) error {
	cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
	if len(cells) != 6 {
		return fmt.Errorf("want 6 cells, found %d", len(cells))
	}
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	status := strings.ToLower(cells[5])
	if !resultStatuses[status] {
		return fmt.Errorf("status %q is not one of not run, pass, fail", cells[5])
	}
	if status == "not run" {
		return nil
	}
	for i, name := range []string{"case", "host and version", "date", "trace", "reviewer"} {
		if cells[i] == "" {
			return fmt.Errorf("a recorded run needs its %s", name)
		}
	}
	return nil
}

func TestEvalResultRowValidationRejectsBadRows(t *testing.T) {
	for _, tc := range []struct {
		row string
		ok  bool
	}{
		{"| `x` | | | | | not run |", true},
		{"| `x` | codex 0.179.2 | 2026-01-02 | traces/x.md | Pat | pass |", true},
		{"| `x` | codex 0.179.2 | 2026-01-02 | traces/x.md | Pat | fail |", true},
		{"| `x` | codex 0.179.2 | 2026-01-02 | | Pat | pass |", false},
		{"| `x` | codex 0.179.2 | 2026-01-02 | traces/x.md | | pass |", false},
		{"| `x` | | | | | maybe |", false},
		{"| `x` | | | not run |", false},
	} {
		if err := checkResultRow(tc.row); (err == nil) != tc.ok {
			t.Errorf("%q: err = %v, want ok=%v", tc.row, err, tc.ok)
		}
	}
}

func TestEvalRunbookRecordsEveryCaseWithValidResults(t *testing.T) {
	file := loadEvals(t, mcpEvalsRel)
	runbook := readSkillFile(t, runbookRel)
	head, results, found := strings.Cut(runbook, "\n## Results")
	if !found {
		t.Fatal("the runbook has no Results section")
	}
	for _, c := range file.Evals {
		id := c.id(t)
		catalogue := 0
		for _, line := range strings.Split(head, "\n") {
			if strings.HasPrefix(line, "|") && strings.Contains(line, "`"+id+"`") {
				catalogue++
			}
		}
		if catalogue != 1 {
			t.Errorf("%s: want one catalogue row, found %d", id, catalogue)
		}
		recorded := 0
		for _, line := range strings.Split(results, "\n") {
			if strings.HasPrefix(line, "|") && strings.Contains(line, "`"+id+"`") {
				recorded++
				if err := checkResultRow(line); err != nil {
					t.Errorf("%s: %v: %s", id, err, line)
				}
			}
		}
		if recorded < 1 {
			t.Errorf("%s: no results row", id)
		}
	}
	for _, link := range []string{"measure-with-mcp.md", "mcp-evals.json"} {
		if !strings.Contains(runbook, link) {
			t.Errorf("the runbook never names %s", link)
		}
	}
}
