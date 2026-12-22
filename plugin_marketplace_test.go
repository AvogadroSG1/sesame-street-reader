package main

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

var (
	hexColorPattern   = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	allowedCategories = map[string]bool{
		"Productivity":          true,
		"Creativity":            true,
		"Developer Tools":       true,
		"Business & Operations": true,
		"Data & Analytics":      true,
		"Communication":         true,
		"Education & Research":  true,
		"Security":              true,
		"Finance":               true,
		"Healthcare":            true,
		"Travel":                true,
		"Entertainment":         true,
		"Other":                 true,
	}
	allowedInstallPolicies = map[string]bool{
		"NOT_AVAILABLE":        true,
		"AVAILABLE":            true,
		"INSTALLED_BY_DEFAULT": true,
	}
	allowedAuthPolicies = map[string]bool{
		"ON_INSTALL": true,
		"ON_USE":     true,
	}
)

func TestCodexMarketplaceAndPluginManifest(t *testing.T) {
	t.Parallel()

	pluginBytes, err := os.ReadFile("plugin.json")
	if err != nil {
		t.Fatalf("read plugin.json: %v", err)
	}
	var plugin struct {
		Schema      string   `json:"$schema"`
		Name        string   `json:"name"`
		Version     string   `json:"version"`
		Description string   `json:"description"`
		Homepage    string   `json:"homepage"`
		Repository  string   `json:"repository"`
		Keywords    []string `json:"keywords"`
		Extensions  struct {
			OpenAI struct {
				OnboardingSkill       string `json:"onboardingSkill"`
				RequiresLocalExecutor bool   `json:"requires_local_executor"`
				Interface             struct {
					DisplayName      string   `json:"displayName"`
					ShortDescription string   `json:"shortDescription"`
					LongDescription  string   `json:"longDescription"`
					DeveloperName    string   `json:"developerName"`
					Category         string   `json:"category"`
					Capabilities     []string `json:"capabilities"`
					WebsiteURL       string   `json:"websiteURL"`
					BrandColor       string   `json:"brandColor"`
					Logo             string   `json:"logo"`
					ComposerIcon     string   `json:"composerIcon"`
					DefaultPrompt    []string `json:"defaultPrompt"`
				} `json:"interface"`
			} `json:"com.openai"`
		} `json:"extensions"`
	}
	if err := json.Unmarshal(pluginBytes, &plugin); err != nil {
		t.Fatalf("parse plugin.json: %v", err)
	}

	if plugin.Schema != "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json" {
		t.Errorf("plugin.json $schema = %q, want Agent Plugins 1.0.0 schema", plugin.Schema)
	}

	oai := plugin.Extensions.OpenAI
	if !oai.RequiresLocalExecutor {
		t.Errorf("extensions.com.openai.requires_local_executor = false, want true")
	}

	assertRelativePluginFile(t, "extensions.com.openai.onboardingSkill", oai.OnboardingSkill)
	assertSkillFrontmatter(t, oai.OnboardingSkill, plugin.Name)

	ui := oai.Interface
	if ui.DisplayName == "" || utf8.RuneCountInString(ui.DisplayName) > 30 || strings.ContainsAny(ui.DisplayName, "\r\n") {
		t.Errorf("interface.displayName %q must be single-line and <= 30 chars", ui.DisplayName)
	}
	if ui.ShortDescription == "" || utf8.RuneCountInString(ui.ShortDescription) > 30 || strings.ContainsAny(ui.ShortDescription, "\r\n") {
		t.Errorf("interface.shortDescription %q must be single-line and <= 30 chars", ui.ShortDescription)
	}
	if ui.LongDescription == "" || utf8.RuneCountInString(ui.LongDescription) > 4000 {
		t.Errorf("interface.longDescription must be 1..4000 chars, got %d", utf8.RuneCountInString(ui.LongDescription))
	}
	if ui.DeveloperName == "" || utf8.RuneCountInString(ui.DeveloperName) > 80 {
		t.Errorf("interface.developerName %q must be 1..80 chars", ui.DeveloperName)
	}
	if !allowedCategories[ui.Category] {
		t.Errorf("interface.category %q is not an allowed OpenAI plugin category", ui.Category)
	}
	if len(ui.Capabilities) == 0 || len(ui.Capabilities) > 20 {
		t.Errorf("interface.capabilities count = %d, want 1..20", len(ui.Capabilities))
	}
	if !strings.HasPrefix(ui.WebsiteURL, "https://") {
		t.Errorf("interface.websiteURL %q must be HTTPS", ui.WebsiteURL)
	}
	if !hexColorPattern.MatchString(ui.BrandColor) {
		t.Errorf("interface.brandColor %q must be a 6-digit hex color", ui.BrandColor)
	}
	if len(ui.DefaultPrompt) == 0 || len(ui.DefaultPrompt) > 3 {
		t.Errorf("interface.defaultPrompt count = %d, want 1..3", len(ui.DefaultPrompt))
	}
	for i, prompt := range ui.DefaultPrompt {
		if prompt == "" || utf8.RuneCountInString(prompt) > 128 || strings.ContainsAny(prompt, "\r\n") || strings.Contains(prompt, "@") {
			t.Errorf("interface.defaultPrompt[%d] %q violates length, single-line, or @mention rule", i, prompt)
		}
	}

	assertSquareSVG(t, "interface.logo", ui.Logo)
	assertSquareSVG(t, "interface.composerIcon", ui.ComposerIcon)

	// Validate .agents/plugins/marketplace.json.
	mpBytes, err := os.ReadFile(filepath.Join(".agents", "plugins", "marketplace.json"))
	if err != nil {
		t.Fatalf("read .agents/plugins/marketplace.json: %v", err)
	}
	var marketplace struct {
		Name      string `json:"name"`
		Interface struct {
			DisplayName string `json:"displayName"`
		} `json:"interface"`
		Plugins []struct {
			Name   string `json:"name"`
			Source struct {
				Source string `json:"source"`
				Path   string `json:"path"`
			} `json:"source"`
			Policy struct {
				Installation   string `json:"installation"`
				Authentication string `json:"authentication"`
			} `json:"policy"`
			Category string `json:"category"`
		} `json:"plugins"`
	}
	if err := json.Unmarshal(mpBytes, &marketplace); err != nil {
		t.Fatalf("parse .agents/plugins/marketplace.json: %v", err)
	}
	if marketplace.Name == "" {
		t.Errorf("marketplace.json name must not be empty")
	}
	if marketplace.Interface.DisplayName == "" {
		t.Errorf("marketplace.json interface.displayName must not be empty")
	}
	if len(marketplace.Plugins) == 0 {
		t.Fatalf("marketplace.json plugins list must not be empty")
	}

	entry := marketplace.Plugins[0]
	if entry.Name != plugin.Name {
		t.Errorf("marketplace plugin name %q does not match plugin.json name %q", entry.Name, plugin.Name)
	}
	if entry.Source.Source != "local" {
		t.Errorf("marketplace plugin source.source = %q, want %q", entry.Source.Source, "local")
	}
	if !strings.HasPrefix(entry.Source.Path, "./") && entry.Source.Path != "." {
		t.Errorf("marketplace plugin source.path %q must start with ./ or be .", entry.Source.Path)
	}
	if _, err := os.Stat(filepath.Join(entry.Source.Path, "plugin.json")); err != nil {
		t.Errorf("marketplace source.path %q does not contain plugin.json: %v", entry.Source.Path, err)
	}
	if !allowedInstallPolicies[entry.Policy.Installation] {
		t.Errorf("marketplace policy.installation %q is invalid", entry.Policy.Installation)
	}
	if !allowedAuthPolicies[entry.Policy.Authentication] {
		t.Errorf("marketplace policy.authentication %q is invalid", entry.Policy.Authentication)
	}
	if !allowedCategories[entry.Category] {
		t.Errorf("marketplace category %q is not an allowed OpenAI plugin category", entry.Category)
	}
}

func assertRelativePluginFile(t *testing.T, field, rel string) {
	t.Helper()
	if !strings.HasPrefix(rel, "./") || strings.Contains(rel, "..") {
		t.Fatalf("%s %q must be a ./-prefixed relative path inside the plugin root", field, rel)
	}
	info, err := os.Stat(filepath.FromSlash(rel))
	if err != nil {
		t.Fatalf("%s %q does not exist: %v", field, rel, err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("%s %q must be a regular file", field, rel)
	}
}

func assertSkillFrontmatter(t *testing.T, rel, pluginName string) {
	t.Helper()
	data, err := os.ReadFile(filepath.FromSlash(rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	text := string(data)
	if !strings.HasPrefix(text, "---\n") {
		t.Fatalf("%s must start with YAML frontmatter", rel)
	}
	rest := strings.TrimPrefix(text, "---\n")
	fm, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		t.Fatalf("%s frontmatter is missing closing ---", rel)
	}
	if strings.TrimSpace(body) == "" {
		t.Fatalf("%s body must not be empty", rel)
	}
	var name, desc string
	for _, line := range strings.Split(fm, "\n") {
		if v, ok := strings.CutPrefix(line, "name:"); ok {
			name = strings.TrimSpace(v)
		}
		if v, ok := strings.CutPrefix(line, "description:"); ok {
			desc = strings.TrimSpace(v)
		}
	}
	if name == "" {
		t.Errorf("%s frontmatter missing name", rel)
	}
	if desc == "" || utf8.RuneCountInString(desc) > 1024 {
		t.Errorf("%s frontmatter description must be 1..1024 chars", rel)
	}
	if len(pluginName)+1+len(name) > 64 {
		t.Errorf("combined plugin:skill identity %q exceeds 64 chars", pluginName+":"+name)
	}
}

func assertSquareSVG(t *testing.T, field, rel string) {
	t.Helper()
	assertRelativePluginFile(t, field, rel)
	data, err := os.ReadFile(filepath.FromSlash(rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	var svg struct {
		XMLName xml.Name `xml:"svg"`
		Width   string   `xml:"width,attr"`
		Height  string   `xml:"height,attr"`
		ViewBox string   `xml:"viewBox,attr"`
	}
	if err := xml.Unmarshal(data, &svg); err != nil {
		t.Fatalf("%s (%s) is not valid SVG XML: %v", field, rel, err)
	}
	w, err := strconv.Atoi(svg.Width)
	if err != nil || w < 48 {
		t.Errorf("%s width = %q, want integer >= 48", field, svg.Width)
	}
	h, err := strconv.Atoi(svg.Height)
	if err != nil || h < 48 {
		t.Errorf("%s height = %q, want integer >= 48", field, svg.Height)
	}
	if w != h {
		t.Errorf("%s dimensions %dx%d must be square", field, w, h)
	}
	if strings.TrimSpace(svg.ViewBox) == "" {
		t.Errorf("%s must define a numeric viewBox", field)
	}
}
