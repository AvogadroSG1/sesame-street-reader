package main

import (
	"github.com/BurntSushi/toml"
)

// parseCodexEntries turns the [mcp_servers.*] tables into list entries.
func parseCodexEntries(text string) []any {
	var doc struct {
		Servers map[string]struct {
			Command string            `toml:"command"`
			Args    []string          `toml:"args"`
			Env     map[string]string `toml:"env"`
			Enabled *bool             `toml:"enabled"`
		} `toml:"mcp_servers"`
	}
	if _, err := toml.Decode(text, &doc); err != nil {
		return nil
	}
	var out []any
	for name, server := range doc.Servers {
		enabled := server.Enabled == nil || *server.Enabled
		out = append(out, map[string]any{
			"name": name, "enabled": enabled,
			"transport": map[string]any{"type": "stdio", "command": server.Command, "args": server.Args, "env": server.Env},
		})
	}
	return out
}
