package hostreg_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostreg"
)

func listCalls(r *rig) int {
	n := 0
	for _, call := range r.calls() {
		if len(call) == 3 && call[0] == "mcp" && call[1] == "list" && call[2] == "--json" {
			n++
		}
	}
	return n
}

// Decision 16: production always repeats the inspection immediately before
// adding an absent entry. No test hook is set here.
func TestRegisterAlwaysInspectsAgainBeforeAddingAnAbsentEntry(t *testing.T) {
	r := newRig(t, "codex")
	if err := r.run("codex"); err != nil {
		t.Fatalf("Run: %v\n%s", err, r.stderr.String())
	}
	if got := listCalls(r); got < 3 {
		t.Fatalf("`codex mcp list --json` ran %d times, want 2 before the add and 1 read-back", got)
	}
}

// The effective Codex entry's consent mode counts: a source that reports the
// same command and arguments but another mode is a conflict.
func TestRegisterCodexEffectiveConsentModeConflictIsAConflict(t *testing.T) {
	r := newRig(t, "codex")
	r.plant(r.codexFile(), r.codexEntry(r.exe, r.wantArgs(), "ask", ""))
	args, _ := json.Marshal(r.wantArgs())
	cmd, _ := json.Marshal(r.exe)
	r.vars["FAKEHOST_REPLACE_LIST"] = `[{"name":"sesame-street-reader","enabled":true,"transport":{"type":"stdio","command":` +
		string(cmd) + `,"args":` + string(args) + `,"env":{"SESAME_MCP_AUTO_INSTALL":"always"}}}]`
	if err := r.run("codex"); !errors.Is(err, hostreg.ErrNotRegistered) {
		t.Fatalf("Run = %v, want ErrNotRegistered\n%s", err, r.stderr.String())
	}
	if strings.Contains(r.stdout.String(), "identical") || len(r.adds()) != 0 {
		t.Fatalf("reported identical or wrote: stdout=%q adds=%q", r.stdout.String(), r.adds())
	}
}

// Q07: an add that fails after a partial write, with an unreadable read-back,
// leaves the state unknown, not absent.
func TestRegisterReportsUnknownStateWhenAddAndReadBackBothFail(t *testing.T) {
	for _, host := range []string{"codex", "pi"} {
		t.Run(host, func(t *testing.T) {
			r := newRig(t, host)
			r.vars["FAKEHOST_ADD_FAIL_CORRUPT"] = "1"
			if err := r.run(host); !errors.Is(err, hostreg.ErrNotRegistered) {
				t.Fatalf("Run = %v, want ErrNotRegistered", err)
			}
			out := r.stderr.String()
			if !strings.Contains(out, "Observed entry state: unknown") || strings.Contains(out, "Observed entry state: absent") {
				t.Errorf("stderr must report an unknown state:\n%s", out)
			}
		})
	}
}

// S06 (registration half): a folder is validated as given. A link followed by
// `..` names another directory than the lexically cleaned path.
func TestRegisterRejectsAFolderWhoseDotDotCrossesALink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks may need privileges on Windows")
	}
	r := newRig(t, "pi")
	base := t.TempDir()
	for _, dir := range []string{filepath.Join(base, "a", "b"), filepath.Join(base, "x")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(base, "x", "link")
	if err := os.Symlink(filepath.Join(base, "a", "b"), link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	r.options.ReadOnlyGiven, r.options.Folders.ReadOnly = true, []string{link + string(filepath.Separator) + ".."}
	r.options.Host = "pi"
	err := hostreg.Run(context.Background(), r.options, r.deps())
	if !errors.Is(err, hostreg.ErrUsage) {
		t.Fatalf("Run = %v, want a usage error\n%s", err, r.stderr.String())
	}
	if len(r.calls()) != 0 {
		t.Errorf("a host ran: %q", r.calls())
	}
}
