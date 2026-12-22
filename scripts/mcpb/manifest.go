package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
)

// bundleName is the manifest name, and the executable's base name.
const bundleName = "sesame-street-reader"

// platform is one MCPB Bundle target. MCPB selects a bundle by operating
// system only, so each target has its own bundle.
type platform struct {
	Name       string // flag value: darwin-arm64 or windows-amd64
	BundleFile string // release file name
	MCPBOS     string // manifest compatibility.platforms value
	Exe        string // executable name under server/
	UV         string // uv file name under server/uv/
	UVArchive  string // official uv release asset
	GOOS       string
	GOARCH     string
}

var platforms = map[string]platform{
	"darwin-arm64": {
		Name: "darwin-arm64", BundleFile: "sesame-street-reader_darwin_arm64.mcpb", MCPBOS: "darwin",
		Exe: "sesame-street-reader", UV: "uv", UVArchive: uvDarwinArchive, GOOS: "darwin", GOARCH: "arm64",
	},
	"windows-amd64": {
		Name: "windows-amd64", BundleFile: "sesame-street-reader_windows_amd64.mcpb", MCPBOS: "win32",
		Exe: "sesame-street-reader.exe", UV: "uv.exe", UVArchive: uvWindowsArchive, GOOS: "windows", GOARCH: "amd64",
	},
}

func lookupPlatform(name string) (platform, error) {
	p, ok := platforms[name]
	if !ok {
		return platform{}, fmt.Errorf("%w: --platform must be darwin-arm64 or windows-amd64, got %q", errUsage, name)
	}
	return p, nil
}

// The manifest mirrors the MCPB 0.4 schema, which rejects unknown keys.
type manifest struct {
	ManifestVersion string                `json:"manifest_version"`
	Name            string                `json:"name"`
	DisplayName     string                `json:"display_name"`
	Version         string                `json:"version"`
	Description     string                `json:"description"`
	Author          manifestAuthor        `json:"author"`
	Repository      manifestRepository    `json:"repository"`
	License         string                `json:"license"`
	Server          manifestServer        `json:"server"`
	UserConfig      map[string]userOption `json:"user_config"`
	Compatibility   manifestCompatibility `json:"compatibility"`
}

type manifestAuthor struct {
	Name string `json:"name"`
}

type manifestRepository struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type manifestServer struct {
	Type       string      `json:"type"`
	EntryPoint string      `json:"entry_point"`
	MCPConfig  manifestMCP `json:"mcp_config"`
}

type manifestMCP struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
}

// userOption is one user_config entry. Default is a string, a boolean, or an
// array of strings.
type userOption struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Multiple    bool   `json:"multiple,omitempty"`
	Default     any    `json:"default"`
}

type manifestCompatibility struct {
	Platforms []string `json:"platforms"`
}

// Launch arguments. Both folder markers stay in the manifest. A standalone
// placeholder expands to one argument per path, and an empty list expands to
// none (docs/wayfinder/mcp-server/issues/16-host-registration.md, MCPB settings).
const (
	readOnlyPlaceholder         = "${user_config.read_only}"
	writablePlaceholder         = "${user_config.writable}"
	writableAnywherePlaceholder = "${user_config.writable_anywhere}"
	writableAnywhereEnv         = grants.WritableAnywhereEnv
	autoInstallPlaceholder      = "${user_config.auto_install}"
	autoInstallEnv              = "SESAME_MCP_AUTO_INSTALL"
)

func launchArgs() []string {
	return []string{"mcp", "--read-only", readOnlyPlaceholder, "--writable", writablePlaceholder}
}

// buildManifest returns the manifest for p at version (X.Y.Z, no leading v).
func buildManifest(p platform, version string) manifest {
	return manifest{
		ManifestVersion: "0.4",
		Name:            bundleName,
		DisplayName:     "Sesame Street Reader",
		Version:         version,
		Description:     "Measure the cognitive load of Markdown and tune it against your own targets.",
		Author:          manifestAuthor{Name: "Peter O'Connor"},
		Repository:      manifestRepository{Type: "git", URL: "https://github.com/AvogadroSG1/sesame-street-reader"},
		License:         "MIT",
		Server: manifestServer{
			Type:       "binary",
			EntryPoint: "server/" + p.Exe,
			MCPConfig: manifestMCP{
				Command: "${__dirname}/server/" + p.Exe,
				Args:    launchArgs(),
				Env: map[string]string{
					autoInstallEnv:      autoInstallPlaceholder,
					writableAnywhereEnv: writableAnywherePlaceholder,
				},
			},
		},
		UserConfig: map[string]userOption{
			"read_only": {
				Type:     "directory",
				Title:    "Read-only folders",
				Multiple: true,
				Default:  []string{},
				Description: "Folders the agent may read but not change. Choose any number. " +
					"Leave this and Writable folders empty to share only the folder the host starts the server in, read-only.",
			},
			"writable": {
				Type:     "directory",
				Title:    "Writable folders",
				Multiple: true,
				Default:  []string{},
				Description: "Folders the agent may read and change. Choose any number. " +
					"Leave this and Read-only folders empty to share only the folder the host starts the server in, read-only.",
			},
			"writable_anywhere": {
				Type:    "boolean",
				Title:   "Allow access anywhere",
				Default: false,
				Description: "Allow reading Markdown and editing Project Config in any folder. " +
					"Cannot be combined with Read-only folders or Writable folders. " +
					"Leave off to share only the chosen folders, or the startup folder read-only when both lists are empty.",
			},
			"auto_install": {
				Type:  "string",
				Title: "Model setup",
				Description: "Whether the server may download the language models that unlock all thirteen metrics. " +
					"The download is several GB and continues after the host exits. " +
					"ask (default) asks once per session, always starts it automatically, and never skips it. " +
					"Any other value counts as never.",
				Default: "ask",
			},
		},
		Compatibility: manifestCompatibility{Platforms: []string{p.MCPBOS}},
	}
}

func (m manifest) marshal() ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

var bundleVersionPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// checkManifest strictly decodes a bundle's manifest.json and checks every
// field this repository promises. It returns the manifest version.
func checkManifest(data []byte, p platform) (string, error) {
	var m manifest
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return "", fmt.Errorf("manifest.json: %w", err)
	}
	if dec.More() {
		return "", errors.New("manifest.json: trailing data after the manifest object")
	}
	var problems []string
	want := func(field, got, want string) {
		if got != want {
			problems = append(problems, fmt.Sprintf("%s = %q, want %q", field, got, want))
		}
	}
	want("manifest_version", m.ManifestVersion, "0.4")
	want("name", m.Name, bundleName)
	want("server.type", m.Server.Type, "binary")
	want("server.entry_point", m.Server.EntryPoint, "server/"+p.Exe)
	want("server.mcp_config.command", m.Server.MCPConfig.Command, "${__dirname}/server/"+p.Exe)
	if !bundleVersionPattern.MatchString(m.Version) {
		problems = append(problems, fmt.Sprintf("version = %q, want X.Y.Z", m.Version))
	}
	if got, want := strings.Join(m.Server.MCPConfig.Args, "\x00"), strings.Join(launchArgs(), "\x00"); got != want {
		problems = append(problems, fmt.Sprintf("server.mcp_config.args = %q, want %q", m.Server.MCPConfig.Args, launchArgs()))
	}
	if len(m.Server.MCPConfig.Env) != 2 ||
		m.Server.MCPConfig.Env[autoInstallEnv] != autoInstallPlaceholder ||
		m.Server.MCPConfig.Env[writableAnywhereEnv] != writableAnywherePlaceholder {
		problems = append(problems, fmt.Sprintf("server.mcp_config.env = %v, want %s=%s and %s=%s",
			m.Server.MCPConfig.Env, autoInstallEnv, autoInstallPlaceholder, writableAnywhereEnv, writableAnywherePlaceholder))
	}
	if len(m.Compatibility.Platforms) != 1 || m.Compatibility.Platforms[0] != p.MCPBOS {
		problems = append(problems, fmt.Sprintf("compatibility.platforms = %v, want [%s]", m.Compatibility.Platforms, p.MCPBOS))
	}
	problems = append(problems, checkUserConfig(m.UserConfig)...)
	if len(problems) > 0 {
		return "", fmt.Errorf("manifest.json: %s", strings.Join(problems, "; "))
	}
	return m.Version, nil
}

func checkUserConfig(config map[string]userOption) []string {
	var problems []string
	if len(config) != 4 {
		problems = append(problems, fmt.Sprintf("user_config has %d settings, want read_only, writable, writable_anywhere and auto_install", len(config)))
	}
	for _, key := range []string{"read_only", "writable"} {
		o, ok := config[key]
		switch {
		case !ok:
			problems = append(problems, "user_config."+key+" is missing")
			continue
		case o.Type != "directory" || !o.Multiple:
			problems = append(problems, fmt.Sprintf("user_config.%s is %s (multiple %v), want a multiple directory", key, o.Type, o.Multiple))
		}
		if list, ok := o.Default.([]any); !ok || len(list) != 0 {
			problems = append(problems, fmt.Sprintf("user_config.%s default = %v, want []", key, o.Default))
		}
		problems = append(problems, checkProse("user_config."+key, o)...)
	}
	if wa, ok := config["writable_anywhere"]; !ok {
		problems = append(problems, "user_config.writable_anywhere is missing")
	} else {
		if v, ok := wa.Default.(bool); wa.Type != "boolean" || wa.Multiple || !ok || v {
			problems = append(problems, fmt.Sprintf("user_config.writable_anywhere is %s (multiple %v, default %v), want a single boolean defaulting to false", wa.Type, wa.Multiple, wa.Default))
		}
		problems = append(problems, checkProse("user_config.writable_anywhere", wa)...)
	}
	o, ok := config["auto_install"]
	if !ok {
		return append(problems, "user_config.auto_install is missing")
	}
	if o.Type != "string" || o.Multiple || o.Default != "ask" {
		problems = append(problems, fmt.Sprintf("user_config.auto_install is %s (multiple %v, default %v), want a single string defaulting to ask", o.Type, o.Multiple, o.Default))
	}
	problems = append(problems, checkProse("user_config.auto_install", o)...)
	for _, value := range []string{"ask", "always", "never"} {
		if !strings.Contains(o.Description, value) {
			problems = append(problems, fmt.Sprintf("user_config.auto_install description does not list %q", value))
		}
	}
	return problems
}

func checkProse(field string, o userOption) []string {
	var problems []string
	if strings.TrimSpace(o.Title) == "" {
		problems = append(problems, field+" has no title")
	}
	if strings.TrimSpace(o.Description) == "" {
		problems = append(problems, field+" has no description")
	}
	return problems
}
