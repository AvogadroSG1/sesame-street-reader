// Package sidecarsetup shares one install lock and one persistent install
// state per Sidecar root. The MCP server and `sidecar install` both use it, so a
// manual repair and an approved background install see each other.
package sidecarsetup

import "strings"

// RepairCommand returns the copyable command that installs the Sidecar into
// root with the executable at exe. Both paths are quoted for the shell of goos:
// PowerShell on Windows, with its call operator, and a POSIX shell elsewhere.
// Quoting is always applied, so a path never changes the shape of the command.
func RepairCommand(goos, exe, root string) string {
	if goos == "windows" {
		return "& " + quotePowerShell(exe) + " sidecar install --dir " + quotePowerShell(root)
	}
	return quotePOSIX(exe) + " sidecar install --dir " + quotePOSIX(root)
}

// quotePOSIX wraps s in single quotes. A single quote cannot appear inside
// them, so it closes the quotes, is escaped, and reopens them.
func quotePOSIX(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// quotePowerShell wraps s in a literal single-quoted string. PowerShell treats
// the typographic single quotes as quotes too, and doubling any of them keeps it
// literal.
func quotePowerShell(s string) string {
	var b strings.Builder
	b.WriteByte('\'')
	for _, r := range s {
		b.WriteRune(r)
		switch r {
		case '\'', '\u2018', '\u2019', '\u201a', '\u201b':
			b.WriteRune(r)
		}
	}
	b.WriteByte('\'')
	return b.String()
}
