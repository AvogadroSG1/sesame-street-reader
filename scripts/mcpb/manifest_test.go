package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
)

// expandMCPBVariables is the MCPB reference rule for replacing ${user_config.*}
// in an args array, ported from replaceVariables in
// github.com/modelcontextprotocol/mcpb src/shared/config.ts at commit
// d66d732877559cc1bb2f3621803cfa7d04c3af7c. A standalone placeholder whose
// value is an array expands to one argument per element, and an empty array
// contributes none. A placeholder with no value stays literal. Inside a longer
// string an array value is not replaced.
//
// Claude Desktop's own expansion is unverified: this is the reference
// implementation only.
func expandMCPBVariables(args []string, variables map[string]any) []string {
	standalone := regexp.MustCompile(`^\$\{user_config\.[^}]+\}$`)
	expanded := []string{}
	for _, item := range args {
		if standalone.MatchString(item) {
			name := strings.TrimSuffix(strings.TrimPrefix(item, "${"), "}")
			switch value := variables[name].(type) {
			case []string:
				expanded = append(expanded, value...)
				continue
			case string:
				expanded = append(expanded, value)
				continue
			}
			expanded = append(expanded, item)
			continue
		}
		expanded = append(expanded, replaceInString(item, variables))
	}
	return expanded
}

func replaceInString(s string, variables map[string]any) string {
	for name, value := range variables {
		if text, ok := value.(string); ok {
			s = strings.ReplaceAll(s, "${"+name+"}", text)
		}
	}
	return s
}

// hostVariables merges the manifest defaults with the user's settings the way
// getMcpConfigForManifest does, keyed as user_config.<key>.
func hostVariables(t *testing.T, m manifest, user map[string]any) map[string]any {
	t.Helper()
	merged := map[string]any{}
	for key, option := range m.UserConfig {
		if option.Default != nil {
			merged[key] = option.Default
		}
	}
	for key, value := range user {
		merged[key] = value
	}
	variables := map[string]any{}
	for key, value := range merged {
		switch v := value.(type) {
		case []string:
			variables["user_config."+key] = v
		case []any:
			list := []string{}
			for _, item := range v {
				list = append(list, fmt.Sprint(item))
			}
			variables["user_config."+key] = list
		default:
			variables["user_config."+key] = fmt.Sprint(v)
		}
	}
	return variables
}

func mustManifest(t *testing.T, name string) manifest {
	t.Helper()
	p, ok := platforms[name]
	if !ok {
		t.Fatalf("no platform %q", name)
	}
	return buildManifest(p, "1.2.3")
}

// The approved settings: key, type, multiple and default are literal.
func TestManifestDeclaresTheFourUserSettings(t *testing.T) {
	data, err := json.Marshal(mustManifest(t, "darwin-arm64").UserConfig)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]map[string]any{
		"read_only":         {"type": "directory", "multiple": true, "default": []any{}},
		"writable":          {"type": "directory", "multiple": true, "default": []any{}},
		"writable_anywhere": {"type": "boolean", "default": false},
		"auto_install":      {"type": "string", "default": "ask"},
	}
	for key, fields := range got {
		// Titles and descriptions are prose: they must exist, not match.
		for _, prose := range []string{"title", "description"} {
			if text, _ := fields[prose].(string); strings.TrimSpace(text) == "" {
				t.Errorf("%s has no %s", key, prose)
			}
			delete(fields, prose)
		}
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("user_config (-want +got):\n%s", diff)
	}
}

// The form lists all three consent values and explains the default access.
func TestManifestDescriptionsExplainAccessAndDownloads(t *testing.T) {
	config := mustManifest(t, "windows-amd64").UserConfig
	for _, value := range []string{"ask", "always", "never"} {
		if !strings.Contains(config["auto_install"].Description, value) {
			t.Errorf("auto_install description does not list %q: %q", value, config["auto_install"].Description)
		}
	}
	if !strings.Contains(strings.ToLower(config["auto_install"].Description), "download") {
		t.Errorf("auto_install description does not mention the download: %q", config["auto_install"].Description)
	}
	for _, key := range []string{"read_only", "writable"} {
		if !strings.Contains(strings.ToLower(config[key].Description), "startup folder") &&
			!strings.Contains(strings.ToLower(config[key].Description), "starts the server") {
			t.Errorf("%s description does not explain the default access: %q", key, config[key].Description)
		}
	}
}

func TestManifestLaunchesTheBundledExecutableWithBothMarkers(t *testing.T) {
	tests := []struct {
		platform string
		command  string
		os       string
	}{
		{"darwin-arm64", "${__dirname}/server/sesame-street-reader", "darwin"},
		{"windows-amd64", "${__dirname}/server/sesame-street-reader.exe", "win32"},
	}
	for _, tt := range tests {
		t.Run(tt.platform, func(t *testing.T) {
			m := mustManifest(t, tt.platform)
			if m.Server.Type != "binary" || m.Server.EntryPoint != strings.TrimPrefix(tt.command, "${__dirname}/") {
				t.Errorf("server = %+v", m.Server)
			}
			cfg := m.Server.MCPConfig
			if cfg.Command != tt.command {
				t.Errorf("command = %q, want %q", cfg.Command, tt.command)
			}
			wantArgs := []string{"mcp", "--read-only", "${user_config.read_only}", "--writable", "${user_config.writable}"}
			if diff := cmp.Diff(wantArgs, cfg.Args); diff != "" {
				t.Errorf("args (-want +got):\n%s", diff)
			}
			wantEnv := map[string]string{
				"SESAME_MCP_AUTO_INSTALL":      "${user_config.auto_install}",
				"SESAME_MCP_WRITABLE_ANYWHERE": "${user_config.writable_anywhere}",
			}
			if diff := cmp.Diff(wantEnv, cfg.Env); diff != "" {
				t.Errorf("env (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff([]string{tt.os}, m.Compatibility.Platforms); diff != "" {
				t.Errorf("platforms (-want +got):\n%s", diff)
			}
			if m.ManifestVersion != "0.4" || m.Name != "sesame-street-reader" || m.Version != "1.2.3" {
				t.Errorf("identity = %q %q %q", m.ManifestVersion, m.Name, m.Version)
			}
		})
	}
}

// Each standalone folder placeholder expands to one argument per path. The real
// mcp argument parser reads the expanded arguments.
func TestManifestSettingsExpandToOneArgumentPerPath(t *testing.T) {
	space := filepath.Join(string(filepath.Separator), "Team Docs")
	notes := filepath.Join(string(filepath.Separator), "notes")
	drafts := filepath.Join(string(filepath.Separator), "Team Drafts")
	tests := []struct {
		name     string
		user     map[string]any
		wantArgs []string
		want     grants.Folders
	}{
		{"neither list", nil,
			[]string{"mcp", "--read-only", "--writable"},
			grants.Folders{}},
		{"read-only list alone", map[string]any{"read_only": []string{space, notes}},
			[]string{"mcp", "--read-only", space, notes, "--writable"},
			grants.Folders{ReadOnly: []string{space, notes}}},
		{"writable list alone", map[string]any{"writable": []string{drafts}},
			[]string{"mcp", "--read-only", "--writable", drafts},
			grants.Folders{Writable: []string{drafts}}},
		{"both lists", map[string]any{"read_only": []string{space}, "writable": []string{drafts, notes}},
			[]string{"mcp", "--read-only", space, "--writable", drafts, notes},
			grants.Folders{ReadOnly: []string{space}, Writable: []string{drafts, notes}}},
		{"explicit empty lists", map[string]any{"read_only": []string{}, "writable": []string{}},
			[]string{"mcp", "--read-only", "--writable"},
			grants.Folders{}},
	}
	for _, platformName := range []string{"darwin-arm64", "windows-amd64"} {
		m := mustManifest(t, platformName)
		for _, tt := range tests {
			t.Run(platformName+"/"+tt.name, func(t *testing.T) {
				argv := expandMCPBVariables(m.Server.MCPConfig.Args, hostVariables(t, m, tt.user))
				if diff := cmp.Diff(tt.wantArgs, argv); diff != "" {
					t.Fatalf("argv (-want +got):\n%s", diff)
				}
				got, help, err := grants.ParseArgs(argv[1:]) // the arguments after `mcp`
				if err != nil || help {
					t.Fatalf("mcp rejected the expanded arguments %q: help=%v err=%v", argv, help, err)
				}
				if diff := cmp.Diff(tt.want, got, cmpEmptyFolders); diff != "" {
					t.Fatalf("folders (-want +got):\n%s", diff)
				}
			})
		}
	}
}

// cmpEmptyFolders treats a nil list and an empty list alike.
var cmpEmptyFolders = cmp.Transformer("nonNil", func(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
})

// An empty list adds no paths, so neither list set uses the same default as a
// plain `mcp` launch: read-only access under the startup directory.
func TestEmptyListsGiveTheDefaultGrant(t *testing.T) {
	m := mustManifest(t, "darwin-arm64")
	argv := expandMCPBVariables(m.Server.MCPConfig.Args, hostVariables(t, m, nil))
	folders, _, err := grants.ParseArgs(argv[1:])
	if err != nil {
		t.Fatal(err)
	}
	start := t.TempDir()
	set, err := grants.New(start, folders)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.Close)
	got := set.Grants()
	if len(got) != 1 || got[0].Dir != filepath.Clean(start) || got[0].Writable {
		t.Fatalf("grants = %#v, want the startup directory read-only", got)
	}
}

// A path with spaces stays one argument, and an unresolved placeholder never
// becomes a Folder Grant.
func TestFolderPathsKeepSpacesAndPlaceholdersAreRejected(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Team Docs and Notes")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	m := mustManifest(t, "windows-amd64")
	argv := expandMCPBVariables(m.Server.MCPConfig.Args, hostVariables(t, m, map[string]any{"read_only": []string{dir}}))
	folders, _, err := grants.ParseArgs(argv[1:])
	if err != nil || len(folders.ReadOnly) != 1 || folders.ReadOnly[0] != dir {
		t.Fatalf("folders = %+v, %v, want the one path %q", folders, err, dir)
	}
	spaced, err := grants.New(t.TempDir(), folders)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(spaced.Close)

	// A host that leaves a placeholder unresolved passes it through literally.
	literal := expandMCPBVariables(m.Server.MCPConfig.Args, map[string]any{})
	folders, _, err = grants.ParseArgs(literal[1:])
	if err != nil {
		t.Fatal(err)
	}
	if rejected, err := grants.New(t.TempDir(), folders); err == nil || !strings.Contains(err.Error(), "placeholder") {
		if rejected != nil {
			t.Cleanup(rejected.Close)
		}
		t.Fatalf("an unresolved placeholder error = %v, want a placeholder rejection", err)
	}
}

// The setting for the install mode reaches the server as SESAME_MCP_AUTO_INSTALL.
func TestAutoInstallSettingFillsTheEnvironment(t *testing.T) {
	m := mustManifest(t, "darwin-arm64")
	for _, tt := range []struct {
		user map[string]any
		want string
	}{
		{nil, "ask"},
		{map[string]any{"auto_install": "always"}, "always"},
		{map[string]any{"auto_install": "never"}, "never"},
	} {
		variables := hostVariables(t, m, tt.user)
		got := expandMCPBVariables([]string{m.Server.MCPConfig.Env["SESAME_MCP_AUTO_INSTALL"]}, variables)
		if diff := cmp.Diff([]string{tt.want}, got); diff != "" {
			t.Errorf("SESAME_MCP_AUTO_INSTALL for %v (-want +got):\n%s", tt.user, diff)
		}
	}
}

func TestWritableAnywhereSettingFillsEnvironmentAndGrants(t *testing.T) {
	m := mustManifest(t, "darwin-arm64")
	start := t.TempDir()
	dir := t.TempDir()

	t.Run("default false with empty folders gives startup dir read-only", func(t *testing.T) {
		vars := hostVariables(t, m, nil)
		argv := expandMCPBVariables(m.Server.MCPConfig.Args, vars)
		envVal := expandMCPBVariables([]string{m.Server.MCPConfig.Env[grants.WritableAnywhereEnv]}, vars)[0]
		if envVal != "false" {
			t.Fatalf("env = %q, want false", envVal)
		}
		anywhere, err := grants.ParseWritableAnywhereEnv(envVal, true)
		if err != nil || anywhere {
			t.Fatalf("ParseWritableAnywhereEnv = %v, %v", anywhere, err)
		}
		folders, _, err := grants.ParseArgs(argv[1:])
		if err != nil {
			t.Fatal(err)
		}
		set, err := grants.New(start, folders)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(set.Close)
		if set.Anywhere() || len(set.Grants()) != 1 || set.Grants()[0].Writable {
			t.Fatalf("grants = %#v (anywhere=%v), want startup dir read-only", set.Grants(), set.Anywhere())
		}
	})

	t.Run("true with empty folders enables anywhere grant", func(t *testing.T) {
		vars := hostVariables(t, m, map[string]any{"writable_anywhere": true})
		argv := expandMCPBVariables(m.Server.MCPConfig.Args, vars)
		if diff := cmp.Diff([]string{"mcp", "--read-only", "--writable"}, argv); diff != "" {
			t.Fatalf("argv (-want +got):\n%s", diff)
		}
		envVal := expandMCPBVariables([]string{m.Server.MCPConfig.Env[grants.WritableAnywhereEnv]}, vars)[0]
		if envVal != "true" {
			t.Fatalf("env = %q, want true", envVal)
		}
		anywhere, err := grants.ParseWritableAnywhereEnv(envVal, true)
		if err != nil || !anywhere {
			t.Fatalf("ParseWritableAnywhereEnv = %v, %v", anywhere, err)
		}
		folders, _, err := grants.ParseArgs(argv[1:])
		if err != nil {
			t.Fatal(err)
		}
		folders.WritableAnywhere = anywhere
		set, err := grants.New(start, folders)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(set.Close)
		if !set.Anywhere() {
			t.Fatal("set.Anywhere() = false, want true")
		}
	})

	t.Run("true with read_only folder is rejected", func(t *testing.T) {
		vars := hostVariables(t, m, map[string]any{"writable_anywhere": true, "read_only": []string{dir}})
		argv := expandMCPBVariables(m.Server.MCPConfig.Args, vars)
		envVal := expandMCPBVariables([]string{m.Server.MCPConfig.Env[grants.WritableAnywhereEnv]}, vars)[0]
		anywhere, err := grants.ParseWritableAnywhereEnv(envVal, true)
		if err != nil || !anywhere {
			t.Fatalf("ParseWritableAnywhereEnv = %v, %v", anywhere, err)
		}
		folders, _, err := grants.ParseArgs(argv[1:])
		if err != nil {
			t.Fatal(err)
		}
		folders.WritableAnywhere = anywhere
		if _, err := grants.New(start, folders); err == nil || !strings.Contains(err.Error(), "cannot be combined") {
			t.Fatalf("New = %v, want conflict error", err)
		}
	})
}

// The reference rule leaves an array out of a longer string. Guard the helper
// so the tests above cannot pass on a looser rule than the reference.
func TestReferenceRuleDoesNotInterpolateArraysIntoLongerStrings(t *testing.T) {
	got := expandMCPBVariables([]string{"--x=${user_config.read_only}"}, map[string]any{"user_config.read_only": []string{"/a"}})
	if diff := cmp.Diff([]string{"--x=${user_config.read_only}"}, got); diff != "" {
		t.Fatalf("(-want +got):\n%s", diff)
	}
}
