package mcpserver

import "fmt"

// InstallModeEnv is the variable a host sets to choose whether setup may start.
const InstallModeEnv = "SESAME_MCP_AUTO_INSTALL"

// InstallMode says whether a measurement may install missing models.
type InstallMode string

// The three install modes. Decision 10 defines them.
const (
	InstallAsk    InstallMode = "ask"
	InstallAlways InstallMode = "always"
	InstallNever  InstallMode = "never"
)

// ParseInstallMode returns the effective mode for the value of
// SESAME_MCP_AUTO_INSTALL. An unset variable selects ask. Only the exact values
// ask, always and never are accepted; anything else, including an empty string,
// selects never and returns a warning to print once on stderr.
func ParseInstallMode(value string, set bool) (InstallMode, string) {
	if !set {
		return InstallAsk, ""
	}
	switch InstallMode(value) {
	case InstallAsk, InstallAlways, InstallNever:
		return InstallMode(value), ""
	}
	return InstallNever, fmt.Sprintf("warning: %s=%q is not valid; using never. Valid values: ask, always, never.", InstallModeEnv, value)
}
