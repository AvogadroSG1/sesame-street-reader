package skillsext_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/AvogadroSG1/sesame-street-reader/internal/skillsext"
)

const alphaSkill = "---\nname: alpha\ndescription: \"First skill. It has a colon: inside.\"\nlicense: MIT\nmetadata:\n  tier: gold\n---\n\n# Alpha\n"

func sum(content string) string {
	digest := sha256.Sum256([]byte(content))
	return "sha256:" + hex.EncodeToString(digest[:])
}

func baseFS() fstest.MapFS {
	return fstest.MapFS{
		"alpha/SKILL.md":            {Data: []byte(alphaSkill)},
		"alpha/references/one.md":   {Data: []byte("one\n")},
		"alpha/scripts/run.py":      {Data: []byte("print('x')\n")},
		"alpha/evals/evals.json":    {Data: []byte(`{"evals":[]}`)},
		"alpha/evals/files/more.md": {Data: []byte("eval fixture\n")},
		"beta/SKILL.md":             {Data: []byte("---\nname: beta\ndescription: Second.\n---\nBeta\n")},
	}
}

func build(t *testing.T, fsys fstest.MapFS) *skillsext.Catalog {
	t.Helper()
	catalog, err := skillsext.NewCatalog(fsys, []string{"alpha", "beta"}, skillsext.BaselineLimits())
	if err != nil {
		t.Fatal(err)
	}
	return catalog
}

func TestManifestEntryCarriesLiteralSizeDigestAndFrontmatter(t *testing.T) {
	catalog := build(t, baseFS())
	skill, ok := catalog.Skill("skill://alpha/SKILL.md")
	if !ok {
		t.Fatal("alpha is not in the catalog")
	}
	if skill.URI != "skill://alpha/SKILL.md" {
		t.Errorf("uri = %q", skill.URI)
	}
	wantFrontmatter := map[string]any{
		"name":        "alpha",
		"description": "First skill. It has a colon: inside.",
		"license":     "MIT",
		"metadata":    map[string]any{"tier": "gold"},
	}
	if fmt.Sprint(skill.Frontmatter) != fmt.Sprint(wantFrontmatter) {
		t.Errorf("frontmatter = %v, want %v", skill.Frontmatter, wantFrontmatter)
	}
	want := []skillsext.SkillResource{
		{URI: "skill://alpha/SKILL.md", Digest: sum(alphaSkill), Size: int64(len(alphaSkill))},
		{URI: "skill://alpha/references/one.md", Digest: sum("one\n"), Size: 4},
		{URI: "skill://alpha/scripts/run.py", Digest: sum("print('x')\n"), Size: 11},
	}
	if fmt.Sprint(skill.Resources) != fmt.Sprint(want) {
		t.Errorf("resources = %v\nwant %v", skill.Resources, want)
	}
}

func TestEvalsAreNeverInTheManifestOrReadable(t *testing.T) {
	catalog := build(t, baseFS())
	for _, uri := range []string{
		"skill://alpha/evals/evals.json",
		"skill://alpha/evals/files/more.md",
		"skill://alpha/references/../evals/evals.json",
		"skill://alpha/%65vals/evals.json",
		"skill://alpha/evals%2Fevals.json",
		"skill://beta/../alpha/evals/evals.json",
		"skill://alpha/./SKILL.md",
		"skill://alpha//SKILL.md",
		"skill://alpha/SKILL.md/",
		"skill://alpha/SKILL.md?x=1",
		"skill://alpha/SKILL.md#frag",
		"skill://alpha",
		"skill://",
		"",
	} {
		if _, ok := catalog.File(uri); ok {
			t.Errorf("File(%q) was served", uri)
		}
	}
	for _, skill := range catalog.Skills() {
		for _, resource := range skill.Resources {
			if strings.Contains(resource.URI, "evals") {
				t.Errorf("manifest lists %s", resource.URI)
			}
		}
	}
}

func TestChangingAnyServedFileChangesItsManifestEntry(t *testing.T) {
	before := build(t, baseFS())
	beforeAlpha, _ := before.Skill("skill://alpha/SKILL.md")

	changed := baseFS()
	changed["alpha/references/one.md"] = &fstest.MapFile{Data: []byte("one!\n")}
	afterAlpha, _ := build(t, changed).Skill("skill://alpha/SKILL.md")
	if fmt.Sprint(afterAlpha.Resources) == fmt.Sprint(beforeAlpha.Resources) {
		t.Error("changing a reference left the manifest unchanged")
	}
	if afterAlpha.Resources[1].Digest != sum("one!\n") || afterAlpha.Resources[1].Size != 5 {
		t.Errorf("changed entry = %v", afterAlpha.Resources[1])
	}
	if afterAlpha.Resources[0] != beforeAlpha.Resources[0] || afterAlpha.Resources[2] != beforeAlpha.Resources[2] {
		t.Error("untouched files changed their entries")
	}

	added := baseFS()
	added["alpha/references/two.md"] = &fstest.MapFile{Data: []byte("two\n")}
	addedAlpha, _ := build(t, added).Skill("skill://alpha/SKILL.md")
	if len(addedAlpha.Resources) != len(beforeAlpha.Resources)+1 {
		t.Errorf("adding a file gave %d resources, want %d", len(addedAlpha.Resources), len(beforeAlpha.Resources)+1)
	}

	removed := baseFS()
	delete(removed, "alpha/scripts/run.py")
	removedAlpha, _ := build(t, removed).Skill("skill://alpha/SKILL.md")
	if len(removedAlpha.Resources) != len(beforeAlpha.Resources)-1 {
		t.Errorf("removing a file gave %d resources", len(removedAlpha.Resources))
	}

	frontmatter := baseFS()
	frontmatter["alpha/SKILL.md"] = &fstest.MapFile{Data: []byte(strings.Replace(alphaSkill, "MIT", "Apache-2.0", 1))}
	frontmatterAlpha, _ := build(t, frontmatter).Skill("skill://alpha/SKILL.md")
	if frontmatterAlpha.Frontmatter["license"] != "Apache-2.0" || frontmatterAlpha.Resources[0].Digest == beforeAlpha.Resources[0].Digest {
		t.Error("a frontmatter change did not reach the entry and the SKILL.md digest")
	}
}

func TestTwoCatalogsOfTheSameFilesAgree(t *testing.T) {
	a, b := build(t, baseFS()), build(t, baseFS())
	if fmt.Sprint(a.Skills()) != fmt.Sprint(b.Skills()) {
		t.Error("two catalogs of the same files differ")
	}
}

func TestFileServesTheSourceBytes(t *testing.T) {
	catalog := build(t, baseFS())
	file, ok := catalog.File("skill://alpha/scripts/run.py")
	if !ok || string(file.Content) != "print('x')\n" {
		t.Fatalf("file = %+v, %v", file, ok)
	}
	if file.MIMEType != "text/x-python" {
		t.Errorf("mime = %q", file.MIMEType)
	}
	skillMD, _ := catalog.File("skill://alpha/SKILL.md")
	if skillMD.MIMEType != "text/markdown" {
		t.Errorf("mime = %q", skillMD.MIMEType)
	}
}

func TestLimitsFailLoudly(t *testing.T) {
	many := fstest.MapFS{"alpha/SKILL.md": {Data: []byte(alphaSkill)}}
	for i := 1; i < 512; i++ {
		many[fmt.Sprintf("alpha/references/f%03d.md", i)] = &fstest.MapFile{Data: []byte("x")}
	}
	if _, err := skillsext.NewCatalog(many, []string{"alpha"}, skillsext.BaselineLimits()); err != nil {
		t.Fatalf("512 files must be accepted: %v", err)
	}
	many["alpha/references/f512.md"] = &fstest.MapFile{Data: []byte("x")}
	if _, err := skillsext.NewCatalog(many, []string{"alpha"}, skillsext.BaselineLimits()); err == nil || !strings.Contains(err.Error(), "513") {
		t.Errorf("513 files: err = %v", err)
	}

	big := fstest.MapFS{"alpha/SKILL.md": {Data: []byte(alphaSkill)}}
	fill := 16*1024*1024 - len(alphaSkill)
	big["alpha/references/big.md"] = &fstest.MapFile{Data: []byte(strings.Repeat("a", fill))}
	if _, err := skillsext.NewCatalog(big, []string{"alpha"}, skillsext.BaselineLimits()); err != nil {
		t.Fatalf("exactly 16 MiB must be accepted: %v", err)
	}
	big["alpha/references/big.md"] = &fstest.MapFile{Data: []byte(strings.Repeat("a", fill+1))}
	if _, err := skillsext.NewCatalog(big, []string{"alpha"}, skillsext.BaselineLimits()); err == nil || !strings.Contains(err.Error(), "16777217") {
		t.Errorf("16 MiB + 1 byte: err = %v", err)
	}
}

func TestEvalsDoNotCountTowardTheLimits(t *testing.T) {
	fsys := fstest.MapFS{"alpha/SKILL.md": {Data: []byte(alphaSkill)}}
	fsys["alpha/evals/huge.json"] = &fstest.MapFile{Data: []byte(strings.Repeat("a", 17*1024*1024))}
	if _, err := skillsext.NewCatalog(fsys, []string{"alpha"}, skillsext.BaselineLimits()); err != nil {
		t.Errorf("an eval file counted against the limit: %v", err)
	}
}

func TestInvalidSkillsFailLoudly(t *testing.T) {
	cases := map[string]fstest.MapFS{
		"no SKILL.md":            {"alpha/references/one.md": {Data: []byte("x")}},
		"no frontmatter":         {"alpha/SKILL.md": {Data: []byte("# Alpha\n")}},
		"unclosed frontmatter":   {"alpha/SKILL.md": {Data: []byte("---\nname: alpha\ndescription: d\n")}},
		"bad yaml":               {"alpha/SKILL.md": {Data: []byte("---\nname: [alpha\ndescription: d\n---\n")}},
		"name differs":           {"alpha/SKILL.md": {Data: []byte("---\nname: other\ndescription: d\n---\n")}},
		"no description":         {"alpha/SKILL.md": {Data: []byte("---\nname: alpha\n---\n")}},
		"unsafe file name":       {"alpha/SKILL.md": {Data: []byte(alphaSkill)}, "alpha/references/a b.md": {Data: []byte("x")}},
		"percent in file name":   {"alpha/SKILL.md": {Data: []byte(alphaSkill)}, "alpha/references/a%65.md": {Data: []byte("x")}},
		"directory missing":      {"beta/SKILL.md": {Data: []byte("---\nname: beta\ndescription: d\n---\n")}},
		"non-string frontmatter": {"alpha/SKILL.md": {Data: []byte("---\nname: alpha\ndescription: d\n1: x\n---\n")}},
	}
	for name, fsys := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := skillsext.NewCatalog(fsys, []string{"alpha"}, skillsext.BaselineLimits()); err == nil {
				t.Error("want an error")
			}
		})
	}
	if _, err := skillsext.NewCatalog(baseFS(), []string{"alpha", "alpha"}, skillsext.BaselineLimits()); err == nil {
		t.Error("a duplicate name must fail")
	}
	if _, err := skillsext.NewCatalog(baseFS(), []string{"Alpha"}, skillsext.BaselineLimits()); err == nil {
		t.Error("an invalid skill name must fail")
	}
}

func TestCRLFSourceKeepsItsBytesAndFrontmatter(t *testing.T) {
	source := strings.ReplaceAll(alphaSkill, "\n", "\r\n")
	catalog, err := skillsext.NewCatalog(fstest.MapFS{"alpha/SKILL.md": {Data: []byte(source)}}, []string{"alpha"}, skillsext.BaselineLimits())
	if err != nil {
		t.Fatal(err)
	}
	skill, _ := catalog.Skill("skill://alpha/SKILL.md")
	if skill.Resources[0].Digest != sum(source) || skill.Frontmatter["name"] != "alpha" {
		t.Errorf("entry = %+v", skill)
	}
}
