package preferences_test

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

func isolatedEnv(t *testing.T) hostenv.Env {
	t.Helper()
	root := t.TempDir()
	return hostenv.New(root, map[string]string{
		"HOME":            root,
		"USERPROFILE":     root,
		"XDG_CONFIG_HOME": filepath.Join(root, "config"),
		"AppData":         filepath.Join(root, "appdata"),
		"LocalAppData":    filepath.Join(root, "localappdata"),
	})
}

func TestIfMatchTokenBindingAndAbsentSentinel(t *testing.T) {
	envA := isolatedEnv(t)
	envB := isolatedEnv(t)

	tokAbsentA, pathA, existsA, err := preferences.UserIfMatch(envA)
	if err != nil {
		t.Fatalf("UserIfMatch(envA): %v", err)
	}
	if existsA {
		t.Fatalf("expected absent file, got exists=true at %s", pathA)
	}
	if tokAbsentA == "" {
		t.Fatal("expected non-empty absent sentinel token")
	}

	tokAbsentB, _, existsB, err := preferences.UserIfMatch(envB)
	if err != nil {
		t.Fatalf("UserIfMatch(envB): %v", err)
	}
	if existsB {
		t.Fatal("expected absent file in envB")
	}
	if tokAbsentA == tokAbsentB {
		t.Fatal("absent tokens for distinct destinations must differ (retargeted destination binding)")
	}

	// Empty or malformed token fails closed and never leaks the token value.
	secretToken := "secret-stale-token-9472"
	edit, err := preferences.NewEdit(map[string]any{"max_sentence_length": int64(18)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "   ", secretToken, tokAbsentB} {
		_, err := preferences.PlanUserWithIfMatch(envA, edit, bad)
		if !errors.Is(err, preferences.ErrIfMatchMismatch) {
			t.Errorf("PlanUserWithIfMatch(%q) err = %v, want ErrIfMatchMismatch", bad, err)
		}
		if err != nil && bad == secretToken && strings.Contains(err.Error(), secretToken) {
			t.Errorf("error leaked raw if_match token: %q", err.Error())
		}
	}

	// Absent-to-created: CLI creates file before MCP commits using absent token.
	if _, err := preferences.Set(preferences.WriteScope{User: true, Env: envA}, []string{"mean_sentence_length=15"}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	tokPresentA, _, existsAfter, err := preferences.UserIfMatch(envA)
	if err != nil {
		t.Fatalf("UserIfMatch after create: %v", err)
	}
	if !existsAfter || tokPresentA == tokAbsentA {
		t.Fatalf("expected present token distinct from absent sentinel: exists=%v same=%v", existsAfter, tokPresentA == tokAbsentA)
	}
	if _, err := preferences.PlanUserWithIfMatch(envA, edit, tokAbsentA); !errors.Is(err, preferences.ErrIfMatchMismatch) {
		t.Fatalf("absent token after creation err = %v, want ErrIfMatchMismatch", err)
	}

	// TOCTOU between PlanUserWithIfMatch and Pending.Commit:
	// Plan succeeds with current token, competing CLI write lands before Commit -> Commit MUST refuse without writing.
	pending, err := preferences.PlanUserWithIfMatch(envA, edit, tokPresentA)
	if err != nil {
		t.Fatalf("PlanUserWithIfMatch(matching): %v", err)
	}
	if _, err := preferences.Set(preferences.WriteScope{User: true, Env: envA}, []string{"nominalization_density=4.5"}); err != nil {
		t.Fatalf("competing Set: %v", err)
	}
	if err := pending.Commit(); !errors.Is(err, preferences.ErrIfMatchMismatch) {
		t.Fatalf("Commit after competing write err = %v, want ErrIfMatchMismatch", err)
	}
	payload, err := preferences.LoadUserIn(envA)
	if err != nil {
		t.Fatalf("LoadUserIn: %v", err)
	}
	if _, ok := payload.Get("max_sentence_length"); ok {
		t.Fatal("stale Commit wrote max_sentence_length despite mismatch")
	}
	if got, ok := payload.Get("nominalization_density"); !ok || got.Value != 4.5 {
		t.Fatalf("competing nominalization_density lost: %+v", got)
	}

	// Matching token succeeds and round-trips exact small float 0.00125, -0.0 -> 0.0, whole float 15.0, int 18.
	tokLatest, _, _, err := preferences.UserIfMatch(envA)
	if err != nil {
		t.Fatalf("UserIfMatch latest: %v", err)
	}
	precEdit, err := preferences.NewEdit(map[string]any{
		"prose_comparison":    0.00125,
		"max_sentence_length": int64(18),
		"list_as_prose":       0.0,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	pending2, err := preferences.PlanUserWithIfMatch(envA, precEdit, tokLatest)
	if err != nil {
		t.Fatalf("PlanUserWithIfMatch latest: %v", err)
	}
	if err := pending2.Commit(); err != nil {
		t.Fatalf("Commit latest: %v", err)
	}
	raw, err := os.ReadFile(pathA)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	text := string(raw)
	for _, want := range []string{"prose_comparison = 0.00125", "max_sentence_length = 18", "nominalization_density = 4.5", "mean_sentence_length = 15.0"} {
		if !strings.Contains(text, want) {
			t.Errorf("TOML missing %q:\n%s", want, text)
		}
	}
}

func TestCrossProcessLockHelperProcess(t *testing.T) {
	target := os.Getenv("SSR_TEST_LOCK_TARGET")
	readyFile := os.Getenv("SSR_TEST_LOCK_READY")
	releaseFile := os.Getenv("SSR_TEST_LOCK_RELEASE")
	if target == "" || readyFile == "" || releaseFile == "" {
		return
	}
	lock, err := preferences.AcquireWriteLock(target)
	if err != nil {
		t.Fatalf("helper AcquireWriteLock: %v", err)
	}
	if err := os.WriteFile(readyFile, []byte("locked"), 0o644); err != nil {
		_ = lock.Release()
		t.Fatalf("helper write ready: %v", err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(releaseFile); err == nil {
			break
		}
		if time.Now().After(deadline) {
			_ = lock.Release()
			t.Fatal("helper timed out waiting for release signal")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := lock.Release(); err != nil {
		t.Fatalf("helper Release: %v", err)
	}
}

func TestCrossProcessLockSerializesSubprocesses(t *testing.T) {
	env := isolatedEnv(t)
	userPath, err := preferences.UserFileIn(env)
	if err != nil {
		t.Fatalf("UserFileIn: %v", err)
	}
	syncDir := t.TempDir()
	readyFile := filepath.Join(syncDir, "ready")
	releaseFile := filepath.Join(syncDir, "release")

	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	cmd := exec.Command(exe, "-test.run=^TestCrossProcessLockHelperProcess$")
	cmd.Env = append(os.Environ(),
		"SSR_TEST_LOCK_TARGET="+userPath,
		"SSR_TEST_LOCK_READY="+readyFile,
		"SSR_TEST_LOCK_RELEASE="+releaseFile,
	)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start helper: %v", err)
	}
	t.Cleanup(func() {
		_ = os.WriteFile(releaseFile, []byte("go"), 0o644)
		if cmd.Process != nil {
			_ = cmd.Wait()
		}
	})

	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(readyFile); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for helper subprocess to acquire lock")
		}
		time.Sleep(10 * time.Millisecond)
	}

	acquired := make(chan error, 1)
	go func() {
		lock, lockErr := preferences.AcquireWriteLock(userPath)
		if lockErr != nil {
			acquired <- lockErr
			return
		}
		acquired <- lock.Release()
	}()

	select {
	case err := <-acquired:
		t.Fatalf("parent acquired lock while child still held it (err=%v)", err)
	case <-time.After(150 * time.Millisecond):
	}

	if err := os.WriteFile(releaseFile, []byte("go"), 0o644); err != nil {
		t.Fatalf("signal release: %v", err)
	}
	select {
	case err := <-acquired:
		if err != nil {
			t.Fatalf("parent AcquireWriteLock/Release after release: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("parent timed out acquiring lock after child released it")
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("helper failed: %v", err)
	}

	// Lock files must not pollute the User Preferences directory.
	if _, err := os.Stat(filepath.Dir(userPath)); !os.IsNotExist(err) {
		t.Errorf("User Preferences directory %s was created/polluted by locking", filepath.Dir(userPath))
	}
}

func TestIfMatchRetargetedOrUnobservableSnapshotFailsWithMismatch(t *testing.T) {
	envA := isolatedEnv(t)
	if _, err := preferences.Set(preferences.WriteScope{User: true, Env: envA}, []string{"nominalization_density=4.5"}); err != nil {
		t.Fatalf("seed envA: %v", err)
	}
	tokOld, pathA, existsA, err := preferences.UserIfMatch(envA)
	if err != nil || !existsA {
		t.Fatalf("UserIfMatch(envA): exists=%v err=%v", existsA, err)
	}
	origA, err := os.ReadFile(pathA)
	if err != nil {
		t.Fatalf("ReadFile(pathA): %v", err)
	}
	edit, err := preferences.NewEdit(map[string]any{"max_sentence_length": int64(18)}, nil)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Retargeted destination whose file exceeds the 1 MiB read cap must return ErrIfMatchMismatch.
	envB := isolatedEnv(t)
	pathB, err := preferences.UserFileIn(envB)
	if err != nil {
		t.Fatalf("UserFileIn(envB): %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(pathB), 0o755); err != nil {
		t.Fatal(err)
	}
	oversized := append([]byte("[targets]\n# "), make([]byte, (1<<20)+128)...)
	for i := 12; i < len(oversized); i++ {
		oversized[i] = 'a'
	}
	if err := os.WriteFile(pathB, oversized, 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := preferences.PlanUserWithIfMatch(envB, edit, tokOld); !errors.Is(err, preferences.ErrIfMatchMismatch) {
		t.Errorf("PlanUserWithIfMatch(retargeted oversized) err = %v, want ErrIfMatchMismatch", err)
	} else if strings.Contains(err.Error(), tokOld) {
		t.Errorf("error leaked raw token: %q", err.Error())
	}

	// 2. Retargeted destination where cogload-preferences.toml is a directory (unobservable snapshot).
	envC := isolatedEnv(t)
	pathC, err := preferences.UserFileIn(envC)
	if err != nil {
		t.Fatalf("UserFileIn(envC): %v", err)
	}
	if err := os.MkdirAll(pathC, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := preferences.PlanUserWithIfMatch(envC, edit, tokOld); !errors.Is(err, preferences.ErrIfMatchMismatch) {
		t.Errorf("PlanUserWithIfMatch(retargeted dir) err = %v, want ErrIfMatchMismatch", err)
	}

	// 3. Same canonical destination replaced with an oversized (> 1 MiB) unobservable file after preview.
	if err := os.WriteFile(pathA, oversized, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := preferences.PlanUserWithIfMatch(envA, edit, tokOld); !errors.Is(err, preferences.ErrIfMatchMismatch) {
		t.Errorf("PlanUserWithIfMatch(same dest oversized) err = %v, want ErrIfMatchMismatch", err)
	}
	afterOversizedA, err := os.ReadFile(pathA)
	if err != nil || len(afterOversizedA) != len(oversized) {
		t.Fatalf("destination A was unexpectedly mutated: len=%d err=%v", len(afterOversizedA), err)
	}
	// Restore A and verify B was never touched.
	if err := os.WriteFile(pathA, origA, 0o644); err != nil {
		t.Fatal(err)
	}
	afterB, err := os.ReadFile(pathB)
	if err != nil || len(afterB) != len(oversized) {
		t.Fatalf("destination B was unexpectedly mutated: len=%d err=%v", len(afterB), err)
	}
}

func TestNewEditPreservesExactJSONNumberInt64(t *testing.T) {
	env := isolatedEnv(t)
	edit, err := preferences.NewEdit(map[string]any{
		"max_sentence_length":  json.Number("9007199254740993"),
		"paragraph_length.max": json.Number("9223372036854775807"),
		"prose_comparison":     json.Number("0.00125"),
	}, nil)
	if err != nil {
		t.Fatalf("NewEdit(exact json.Number): %v", err)
	}
	pending, err := preferences.PlanUser(env, edit)
	if err != nil {
		t.Fatalf("PlanUser: %v", err)
	}
	if err := pending.Commit(); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	userPath, err := preferences.UserFileIn(env)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(userPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{
		"max_sentence_length = 9007199254740993",
		"max = 9223372036854775807",
		"prose_comparison = 0.00125",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("TOML missing %q:\n%s", want, text)
		}
	}
	payload, err := preferences.LoadUserIn(env)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := payload.Get("max_sentence_length"); !ok || got.Value != int64(9007199254740993) {
		t.Errorf("loaded max_sentence_length = %#v (%T), want int64(9007199254740993)", got.Value, got.Value)
	}
	if got, ok := payload.Get("paragraph_length.max"); !ok || got.Value != int64(9223372036854775807) {
		t.Errorf("loaded paragraph_length.max = %#v (%T), want int64(9223372036854775807)", got.Value, got.Value)
	}

	for _, bad := range []json.Number{
		"9223372036854775808",
		"99999999999999999999999999999",
		"-1",
		"9007199254740993.5",
	} {
		if _, err := preferences.NewEdit(map[string]any{"max_sentence_length": bad}, nil); err == nil {
			t.Errorf("NewEdit(max_sentence_length=%s) succeeded, want error", bad)
		}
	}
}
