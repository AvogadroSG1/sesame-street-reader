package features

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cucumber/godog"
	"github.com/tidwall/gjson"
)

// nativeSkillNames is the writer and the four Mermaid skills in serving order,
// typed from the work item. It never comes from the server.
var nativeSkillNames = []string{"cognitive-load-writer", "mermaid-base", "mermaid-diagram-builder", "mermaid-preview-refinement", "mermaid-publishing"}

func registerMCPSkillSteps(sc *godog.ScenarioContext, w *world) {
	sc.Step(`^the capabilities declare the Skills extension and Resources$`, w.capabilitiesDeclareSkills)
	sc.Step(`^the host pages skills/list to the end$`, w.hostPagesSkills)
	sc.Step(`^the host calls skills/list with the cursor "([^"]*)"$`, w.hostListsSkillsWithCursor)
	sc.Step(`^the host calls skills/get for "([^"]*)"$`, w.hostGetsSkill)
	sc.Step(`^the host reads the resource "([^"]*)"$`, w.hostReadsResource)
	sc.Step(`^the pages list the writer and the four Mermaid skills exactly once$`, w.pagesListEverySkillOnce)
	sc.Step(`^every page is complete with a ttlMs and a cacheScope$`, w.pagesAreCompleteAndCacheable)
	sc.Step(`^every listed file matches its size and SHA-256 digest on disk$`, w.listedFilesMatchDisk)
	sc.Step(`^every listed skill has the frontmatter of its SKILL.md on disk$`, w.listedFrontmatterMatchesDisk)
	sc.Step(`^no listed file is an eval$`, w.noListedEval)
	sc.Step(`^skills/get returns the listed entry for every skill with a ttlMs and a cacheScope$`, w.getMatchesList)
	sc.Step(`^every listed file reads as the exact bytes of its file on disk$`, w.listedFilesReadExactly)
}

func (w *world) capabilitiesDeclareSkills() error {
	caps := gjson.Get(w.stdout, "result.capabilities")
	extension := caps.Get("extensions").Get(strings.ReplaceAll("io.modelcontextprotocol/skills", ".", `\.`))
	if !extension.Exists() {
		return fmt.Errorf("the capabilities lack io.modelcontextprotocol/skills: %s", caps.Raw)
	}
	if !caps.Get("resources").Exists() {
		return fmt.Errorf("the capabilities lack resources: %s", caps.Raw)
	}
	return nil
}

func (w *world) hostPagesSkills() error {
	w.skillPages = nil
	cursor := ""
	for range 20 {
		params := `{}`
		if cursor != "" {
			params = fmt.Sprintf(`{"cursor":%q}`, cursor)
		}
		page, err := w.call("skills/list", params)
		if err != nil {
			return err
		}
		if gjson.Get(page, "error").Exists() {
			return fmt.Errorf("skills/list failed: %s", page)
		}
		w.skillPages = append(w.skillPages, page)
		cursor = gjson.Get(page, "result.nextCursor").String()
		if cursor == "" {
			return nil
		}
	}
	return fmt.Errorf("skills/list never ended")
}

func (w *world) hostListsSkillsWithCursor(cursor string) error {
	_, err := w.call("skills/list", fmt.Sprintf(`{"cursor":%q}`, cursor))
	return err
}

func (w *world) hostGetsSkill(uri string) error {
	_, err := w.call("skills/get", fmt.Sprintf(`{"uri":%q}`, uri))
	return err
}

func (w *world) hostReadsResource(uri string) error {
	_, err := w.call("resources/read", fmt.Sprintf(`{"uri":%q}`, uri))
	return err
}

// listedSkills returns every entry of every walked page.
func (w *world) listedSkills() ([]gjson.Result, error) {
	var skills []gjson.Result
	for _, page := range w.skillPages {
		skills = append(skills, gjson.Get(page, "result.skills").Array()...)
	}
	if len(skills) == 0 {
		return nil, fmt.Errorf("the host has walked no skills/list page")
	}
	return skills, nil
}

func (w *world) pagesListEverySkillOnce() error {
	skills, err := w.listedSkills()
	if err != nil {
		return err
	}
	var names []string
	for _, skill := range skills {
		names = append(names, skill.Get("frontmatter.name").String())
	}
	if strings.Join(names, ",") != strings.Join(nativeSkillNames, ",") {
		return fmt.Errorf("listed %v, want %v", names, nativeSkillNames)
	}
	if len(w.skillPages) < 2 {
		return fmt.Errorf("the list came in %d page, want paging", len(w.skillPages))
	}
	return nil
}

func (w *world) pagesAreCompleteAndCacheable() error {
	for i, page := range w.skillPages {
		if got := gjson.Get(page, "result.resultType").String(); got != "complete" {
			return fmt.Errorf("page %d resultType = %q", i, got)
		}
		if gjson.Get(page, "result.ttlMs").Int() <= 0 || gjson.Get(page, "result.cacheScope").String() == "" {
			return fmt.Errorf("page %d lacks ttlMs or cacheScope: %.200s", i, page)
		}
	}
	return nil
}

func skillDiskPath(uri string) string {
	return filepath.Join("..", "skills", filepath.FromSlash(strings.TrimPrefix(uri, "skill://")))
}

func (w *world) listedFilesMatchDisk() error {
	skills, err := w.listedSkills()
	if err != nil {
		return err
	}
	for _, skill := range skills {
		for _, resource := range skill.Get("resources").Array() {
			uri := resource.Get("uri").String()
			data, err := os.ReadFile(skillDiskPath(uri))
			if err != nil {
				return fmt.Errorf("%s: %w", uri, err)
			}
			sum := sha256.Sum256(data)
			if got, want := resource.Get("digest").String(), "sha256:"+hex.EncodeToString(sum[:]); got != want {
				return fmt.Errorf("%s digest = %s, want %s", uri, got, want)
			}
			if got := resource.Get("size").Int(); got != int64(len(data)) {
				return fmt.Errorf("%s size = %d, want %d", uri, got, len(data))
			}
		}
	}
	return nil
}

func (w *world) listedFrontmatterMatchesDisk() error {
	skills, err := w.listedSkills()
	if err != nil {
		return err
	}
	for _, skill := range skills {
		data, err := os.ReadFile(skillDiskPath(skill.Get("uri").String()))
		if err != nil {
			return err
		}
		block := strings.SplitN(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n---\n", 2)[0]
		fields := map[string]string{}
		for _, line := range strings.Split(strings.TrimPrefix(block, "---\n"), "\n") {
			key, value, _ := strings.Cut(line, ": ")
			fields[key] = value
		}
		frontmatter := skill.Get("frontmatter").Map()
		if len(frontmatter) != len(fields) {
			return fmt.Errorf("%s frontmatter has %d fields, the file has %d", skill.Get("uri").String(), len(frontmatter), len(fields))
		}
		for key, value := range fields {
			if got := frontmatter[key].String(); got != value {
				return fmt.Errorf("%s frontmatter %s = %q, want %q", skill.Get("uri").String(), key, got, value)
			}
		}
	}
	return nil
}

func (w *world) noListedEval() error {
	for _, page := range w.skillPages {
		if strings.Contains(page, "evals") {
			return fmt.Errorf("a page mentions evals: %.200s", page)
		}
	}
	return nil
}

func (w *world) getMatchesList() error {
	skills, err := w.listedSkills()
	if err != nil {
		return err
	}
	for _, skill := range skills {
		response, err := w.call("skills/get", fmt.Sprintf(`{"uri":%q}`, skill.Get("uri").String()))
		if err != nil {
			return err
		}
		if got := gjson.Get(response, "result.skill").Raw; got != skill.Raw {
			return fmt.Errorf("skills/get %s differs from its list entry:\n%s\n%s", skill.Get("uri").String(), got, skill.Raw)
		}
		if gjson.Get(response, "result.resultType").String() != "complete" || gjson.Get(response, "result.ttlMs").Int() <= 0 || gjson.Get(response, "result.cacheScope").String() == "" {
			return fmt.Errorf("skills/get result lacks its envelope: %.200s", response)
		}
	}
	return nil
}

func (w *world) listedFilesReadExactly() error {
	skills, err := w.listedSkills()
	if err != nil {
		return err
	}
	for _, skill := range skills {
		for _, resource := range skill.Get("resources").Array() {
			uri := resource.Get("uri").String()
			response, err := w.call("resources/read", fmt.Sprintf(`{"uri":%q}`, uri))
			if err != nil {
				return err
			}
			want, err := os.ReadFile(skillDiskPath(uri))
			if err != nil {
				return err
			}
			contents := gjson.Get(response, "result.contents.0")
			if contents.Get("uri").String() != uri || contents.Get("text").String() != string(want) {
				return fmt.Errorf("%s did not read as the exact bytes on disk: %.200s", uri, response)
			}
		}
	}
	return nil
}
