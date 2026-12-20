package hostenv_test

import (
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

// Windows spells the variable LOCALAPPDATA in the process block while the
// standard library asks for LocalAppData. An explicit Env must find it too.
func TestExplicitEnvironmentIgnoresVariableNameCaseOnWindows(t *testing.T) {
	env := hostenv.New("", map[string]string{"LOCALAPPDATA": `C:\\cache`, "APPDATA": `C:\\config`})

	if got, err := env.UserCacheDir(); err != nil || got != `C:\\cache` {
		t.Fatalf("UserCacheDir = %q, %v, want C:\\\\cache", got, err)
	}
	if got, err := env.UserConfigDir(); err != nil || got != `C:\\config` {
		t.Fatalf("UserConfigDir = %q, %v, want C:\\\\config", got, err)
	}
	if got := env.With("Probe", "x").Getenv("PROBE"); got != "x" {
		t.Fatalf("Getenv(PROBE) after With(Probe) = %q, want x", got)
	}
}
