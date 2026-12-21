// Command fakehost stands in for the Codex and Pi command lines in tests. It is
// built under the name codex or pi and behaves by that name. It keeps its
// settings in the same files the real hosts use, so a test can plant an entry
// and read back what a registration saved. It never reads real settings: its
// locations come from CODEX_HOME, PI_CODING_AGENT_DIR and HOME, which a test
// sets to a temporary folder.
//
// Test switches, all read from the environment:
//
//	FAKEHOST_LOG           file that receives one JSON argv line per call
//	FAKEHOST_VERSION       text printed for --version
//	FAKEHOST_NO_ENV_FLAG   hide --env from `mcp add --help`
//	FAKEHOST_EXTRA_LIST    JSON array appended to `codex mcp list --json`
//	FAKEHOST_ADD_FAIL      make `mcp add` fail and print a secret marker
//	FAKEHOST_ADD_FAIL_CORRUPT make `mcp add` write a broken settings file, then fail
//	FAKEHOST_REPLACE_LIST  JSON array that replaces the whole `codex mcp list --json` output
//	FAKEHOST_ADD_NOOP      make `mcp add` succeed without saving
//	FAKEHOST_ADD_DIFFERENT make `mcp add` save a different command
//	FAKEHOST_ADD_DELAY_MS  sleep inside `mcp add` before saving
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const secretMarker = "fakehost-secret-token-7741"

func main() {
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(os.Args[0])), ".exe")
	args := os.Args[1:]
	logCall(args)
	switch {
	case len(args) == 1 && args[0] == "--version":
		version := os.Getenv("FAKEHOST_VERSION")
		if version == "" {
			version = map[string]string{"codex": "codex-cli 0.179.2", "pi": "1.10.0"}[name]
		}
		fmt.Println(version)
	case len(args) == 2 && args[0] == "mcp" && args[1] == "--help":
		fmt.Println("Usage: " + name + " mcp <add|list|remove>")
	case len(args) == 3 && args[0] == "mcp" && args[1] == "add" && args[2] == "--help":
		fmt.Println("Usage: " + name + " mcp add <name> -- <command> [args]...")
		if os.Getenv("FAKEHOST_NO_ENV_FLAG") == "" {
			fmt.Println("  --env KEY=VALUE   environment variable for the server")
		}
	case len(args) == 3 && args[0] == "mcp" && args[1] == "list" && args[2] == "--help":
		fmt.Println("Usage: " + name + " mcp list [--json]")
		fmt.Println("  --json   print the servers as JSON")
	case len(args) == 3 && args[0] == "mcp" && args[1] == "list" && args[2] == "--json" && name == "codex":
		list()
	case len(args) >= 3 && args[0] == "mcp" && args[1] == "add":
		add(name, args[2:])
	default:
		fmt.Fprintln(os.Stderr, "fakehost: unsupported call")
		os.Exit(64)
	}
}

func logCall(args []string) {
	path := os.Getenv("FAKEHOST_LOG")
	if path == "" {
		return
	}
	line, _ := json.Marshal(args)
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer func() { _ = file.Close() }()
	_, _ = file.Write(append(line, '\n'))
}

func home() string {
	if h := os.Getenv("HOME"); h != "" {
		return h
	}
	return os.Getenv("USERPROFILE")
}

func codexFile() string {
	if dir := os.Getenv("CODEX_HOME"); dir != "" {
		return filepath.Join(dir, "config.toml")
	}
	return filepath.Join(home(), ".codex", "config.toml")
}

func piFile() string {
	if dir := os.Getenv("PI_CODING_AGENT_DIR"); dir != "" {
		return filepath.Join(dir, "mcp.json")
	}
	return filepath.Join(home(), ".pi", "agent", "mcp.json")
}

type saved struct {
	Name    string
	Command string
	Args    []string
	Env     map[string]string
}

// add handles: <name> [--env K=V]... -- <command> [args]...
func add(host string, args []string) {
	if os.Getenv("FAKEHOST_ADD_FAIL_CORRUPT") != "" {
		path := codexFile()
		if host == "pi" {
			path = piFile()
		}
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		_ = os.WriteFile(path, []byte("[broken {"), 0o644)
		fmt.Fprintln(os.Stderr, "fakehost: cannot save "+secretMarker)
		os.Exit(1)
	}
	if os.Getenv("FAKEHOST_ADD_FAIL") != "" {
		fmt.Fprintln(os.Stderr, "fakehost: cannot save "+secretMarker)
		os.Exit(1)
	}
	entry := saved{Name: args[0], Env: map[string]string{}}
	rest := args[1:]
	for len(rest) > 0 {
		if rest[0] == "--" {
			rest = rest[1:]
			break
		}
		if rest[0] == "--env" && len(rest) > 1 {
			key, value, _ := strings.Cut(rest[1], "=")
			entry.Env[key] = value
			rest = rest[2:]
			continue
		}
		fmt.Fprintln(os.Stderr, "fakehost: unexpected "+rest[0])
		os.Exit(64)
	}
	if len(rest) == 0 {
		fmt.Fprintln(os.Stderr, "fakehost: missing command")
		os.Exit(64)
	}
	entry.Command, entry.Args = rest[0], rest[1:]
	if ms, _ := strconv.Atoi(os.Getenv("FAKEHOST_ADD_DELAY_MS")); ms > 0 {
		time.Sleep(time.Duration(ms) * time.Millisecond)
	}
	if os.Getenv("FAKEHOST_ADD_NOOP") != "" {
		return
	}
	if os.Getenv("FAKEHOST_ADD_DIFFERENT") != "" {
		entry.Command += ".other"
	}
	var err error
	if host == "codex" {
		err = saveCodex(entry)
	} else {
		err = savePi(entry)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "fakehost:", err)
		os.Exit(1)
	}
	fmt.Println("Added global MCP server '" + entry.Name + "'.")
}

func quote(s string) string { b, _ := json.Marshal(s); return string(b) }

func saveCodex(entry saved) error {
	path := codexFile()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	existing, _ := os.ReadFile(path)
	var b strings.Builder
	b.Write(existing)
	if len(existing) > 0 && !strings.HasSuffix(string(existing), "\n") {
		b.WriteString("\n")
	}
	b.WriteString("\n[mcp_servers." + entry.Name + "]\n")
	b.WriteString("command = " + quote(entry.Command) + "\n")
	parts := make([]string, len(entry.Args))
	for i, a := range entry.Args {
		parts[i] = quote(a)
	}
	b.WriteString("args = [" + strings.Join(parts, ", ") + "]\n")
	if len(entry.Env) > 0 {
		b.WriteString("\n[mcp_servers." + entry.Name + ".env]\n")
		for k, v := range entry.Env {
			b.WriteString(k + " = " + quote(v) + "\n")
		}
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func savePi(entry saved) error {
	path := piFile()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	doc := map[string]any{}
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &doc)
	}
	servers, _ := doc["mcpServers"].(map[string]any)
	if servers == nil {
		servers = map[string]any{}
	}
	servers[entry.Name] = map[string]any{"command": entry.Command, "args": entry.Args, "env": entry.Env}
	doc["mcpServers"] = servers
	data, _ := json.MarshalIndent(doc, "", "  ")
	return os.WriteFile(path, data, 0o644)
}

// list prints the user entries of config.toml in the shape the registrar reads,
// then any FAKEHOST_EXTRA_LIST entries, which stand for a project override.
func list() {
	if replace := os.Getenv("FAKEHOST_REPLACE_LIST"); replace != "" {
		fmt.Println(replace)
		return
	}
	out := []any{}
	if data, err := os.ReadFile(codexFile()); err == nil {
		out = append(out, parseCodexEntries(string(data))...)
	}
	if extra := os.Getenv("FAKEHOST_EXTRA_LIST"); extra != "" {
		var more []any
		if err := json.Unmarshal([]byte(extra), &more); err == nil {
			out = append(out, more...)
		}
	}
	data, _ := json.Marshal(out)
	fmt.Println(string(data))
}
