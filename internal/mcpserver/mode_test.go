package mcpserver_test

import (
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
)

// Decision 10: an unset variable selects ask; only the exact values ask, always
// and never are accepted; any other value, including an empty string, selects
// never and warns.
func TestParseInstallMode(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value string
		set   bool
		want  mcpserver.InstallMode
		warn  bool
	}{
		{"unset", "", false, mcpserver.InstallAsk, false},
		{"ask", "ask", true, mcpserver.InstallAsk, false},
		{"always", "always", true, mcpserver.InstallAlways, false},
		{"never", "never", true, mcpserver.InstallNever, false},
		{"empty", "", true, mcpserver.InstallNever, true},
		{"mixed case", "Always", true, mcpserver.InstallNever, true},
		{"misspelled", "alwys", true, mcpserver.InstallNever, true},
		{"padded", " ask", true, mcpserver.InstallNever, true},
	} {
		got, warning := mcpserver.ParseInstallMode(tc.value, tc.set)
		if got != tc.want {
			t.Errorf("%s: mode = %q, want %q", tc.name, got, tc.want)
		}
		if (warning != "") != tc.warn {
			t.Errorf("%s: warning = %q, want warning %v", tc.name, warning, tc.warn)
		}
		if tc.warn && !strings.Contains(warning, "ask, always, never") {
			t.Errorf("%s: warning %q does not list the valid values", tc.name, warning)
		}
	}
}
