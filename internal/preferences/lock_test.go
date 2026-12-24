package preferences

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

func TestCrossProcessLockIndependentOfTmpDirHelperProcess(t *testing.T) {
	target := os.Getenv("SSR_TEST_LOCK_TMPDIR_TARGET")
	readyFile := os.Getenv("SSR_TEST_LOCK_TMPDIR_READY")
	releaseFile := os.Getenv("SSR_TEST_LOCK_TMPDIR_RELEASE")
	if target == "" || readyFile == "" || releaseFile == "" {
		return
	}
	lock, err := AcquireWriteLock(target)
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

func TestCrossProcessLockSerializesAcrossDifferentTmpDirs(t *testing.T) {
	root := t.TempDir()
	userPath := filepath.Join(root, "config", "sesame-street-reader", filename)
	parentTmp := filepath.Join(root, "tmp-parent")
	childTmp := filepath.Join(root, "tmp-child")
	for _, d := range []string{parentTmp, childTmp} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("TMPDIR", parentTmp)
	t.Setenv("TMP", parentTmp)
	t.Setenv("TEMP", parentTmp)

	readyFile := filepath.Join(root, "ready")
	releaseFile := filepath.Join(root, "release")
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	cmd := exec.Command(exe, "-test.run=^TestCrossProcessLockIndependentOfTmpDirHelperProcess$")
	cmd.Env = append(os.Environ(),
		"TMPDIR="+childTmp,
		"TMP="+childTmp,
		"TEMP="+childTmp,
		"HOME="+filepath.Join(root, "fake-child-home"),
		"SSR_TEST_LOCK_TMPDIR_TARGET="+userPath,
		"SSR_TEST_LOCK_TMPDIR_READY="+readyFile,
		"SSR_TEST_LOCK_TMPDIR_RELEASE="+releaseFile,
	)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start helper: %v", err)
	}
	waitedHelper := false
	t.Cleanup(func() {
		_ = os.WriteFile(releaseFile, []byte("go"), 0o644)
		if !waitedHelper && cmd.Process != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})

	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(readyFile); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("helper did not acquire lock in time")
		}
		time.Sleep(10 * time.Millisecond)
	}

	acquired := make(chan error, 1)
	go func() {
		lock, lockErr := AcquireWriteLock(userPath)
		if lockErr != nil {
			acquired <- lockErr
			return
		}
		acquired <- lock.Release()
	}()

	// Deterministic check: while helper holds the lock (before releaseFile exists),
	// parent must not acquire it.
	select {
	case err := <-acquired:
		t.Fatalf("parent acquired lock before helper released (err=%v); different TMPDIR/HOME did not share lock root", err)
	case <-time.After(150 * time.Millisecond):
	}

	if err := os.WriteFile(releaseFile, []byte("go"), 0o644); err != nil {
		t.Fatalf("write releaseFile: %v", err)
	}

	select {
	case err := <-acquired:
		if err != nil {
			t.Fatalf("parent AcquireWriteLock/Release: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("parent did not acquire lock after helper released")
	}

	waitedHelper = true
	if err := cmd.Wait(); err != nil {
		t.Fatalf("helper failed: %v", err)
	}
	if _, err := os.Stat(filepath.Dir(userPath)); !os.IsNotExist(err) {
		t.Errorf("User Preferences directory %s was created by locking", filepath.Dir(userPath))
	}
}

func TestCanonicalTargetPathCaseAliasEquivalence(t *testing.T) {
	root := t.TempDir()
	mixedAncestor := filepath.Join(root, "MyConfigRoot")
	if err := os.MkdirAll(mixedAncestor, 0o755); err != nil {
		t.Fatal(err)
	}
	upperAncestor := filepath.Join(root, "MYCONFIGROOT")
	lowerAncestor := filepath.Join(root, "myconfigroot")

	isCI := caseInsensitiveDir(mixedAncestor)

	envMixed := hostenv.New(root, map[string]string{"HOME": root, "XDG_CONFIG_HOME": filepath.Join(mixedAncestor, "SubDir")})
	envUpper := hostenv.New(root, map[string]string{"HOME": root, "XDG_CONFIG_HOME": filepath.Join(upperAncestor, "SUBDIR")})
	envLower := hostenv.New(root, map[string]string{"HOME": root, "XDG_CONFIG_HOME": filepath.Join(lowerAncestor, "subdir")})

	tokMixed, pathMixed, existsMixed, err := UserIfMatch(envMixed)
	if err != nil || existsMixed {
		t.Fatalf("UserIfMatch(mixed): exists=%v err=%v", existsMixed, err)
	}
	tokUpper, pathUpper, _, err := UserIfMatch(envUpper)
	if err != nil {
		t.Fatalf("UserIfMatch(upper): %v", err)
	}
	tokLower, pathLower, _, err := UserIfMatch(envLower)
	if err != nil {
		t.Fatalf("UserIfMatch(lower): %v", err)
	}

	destMixed, err := resolveTargetDestination(pathMixed)
	if err != nil {
		t.Fatal(err)
	}
	destUpper, err := resolveTargetDestination(pathUpper)
	if err != nil {
		t.Fatal(err)
	}
	destLower, err := resolveTargetDestination(pathLower)
	if err != nil {
		t.Fatal(err)
	}

	if isCI {
		if tokMixed != tokUpper || tokMixed != tokLower {
			t.Fatalf("case-insensitive FS produced different absent tokens: mixed=%q upper=%q lower=%q", tokMixed, tokUpper, tokLower)
		}
		if destMixed.canonicalKey != destUpper.canonicalKey || destMixed.canonicalKey != destLower.canonicalKey {
			t.Fatalf("case-insensitive FS produced different canonical keys: mixed=%q upper=%q lower=%q", destMixed.canonicalKey, destUpper.canonicalKey, destLower.canonicalKey)
		}
		if err := os.MkdirAll(filepath.Dir(pathMixed), 0o700); err != nil {
			t.Fatal(err)
		}
		tokAfterMkdir, _, existsAfterMkdir, err := UserIfMatch(envLower)
		if err != nil || existsAfterMkdir {
			t.Fatalf("UserIfMatch after mkdir: exists=%v err=%v", existsAfterMkdir, err)
		}
		if tokAfterMkdir != tokMixed {
			t.Fatalf("absent token changed after parent dir creation: before=%q after=%q", tokMixed, tokAfterMkdir)
		}
	} else {
		if tokMixed == tokUpper || destMixed.canonicalKey == destUpper.canonicalKey {
			t.Fatalf("case-sensitive FS collapsed distinct paths: %q vs %q", destMixed.canonicalKey, destUpper.canonicalKey)
		}
	}
}

func TestPlanUserWithIfMatchRejectsMalformedTokenWithoutReadingFile(t *testing.T) {
	root := t.TempDir()
	env := hostenv.New(root, map[string]string{
		"HOME":            root,
		"USERPROFILE":     root,
		"XDG_CONFIG_HOME": filepath.Join(root, "config"),
	})
	userFile, err := UserFileIn(env)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(userFile), 0o700); err != nil {
		t.Fatal(err)
	}
	oversized := strings.Repeat("x", maxPreferenceBytes+32)
	if err := os.WriteFile(userFile, []byte(oversized), 0o600); err != nil {
		t.Fatal(err)
	}
	edit, err := NewEdit(map[string]any{"max_sentence_length": int64(18)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "not-a-token", "v1:short", "v1:" + strings.Repeat("A", 64), "v2:" + strings.Repeat("a", 64)} {
		if _, err := PlanUserWithIfMatch(env, edit, bad); !errors.Is(err, ErrIfMatchMismatch) {
			t.Errorf("PlanUserWithIfMatch(%q) = %v, want ErrIfMatchMismatch without reading file", bad, err)
		}
	}
}

func TestAcquireWriteLockContextRespectsCancellation(t *testing.T) {
	target := filepath.Join(t.TempDir(), "config", "sesame-street-reader", filename)
	held, err := AcquireWriteLock(target)
	if err != nil {
		t.Fatalf("AcquireWriteLock: %v", err)
	}
	defer func() { _ = held.Release() }()

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err = AcquireWriteLockContext(ctx, target)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("AcquireWriteLockContext err = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("AcquireWriteLockContext took %v instead of aborting on context cancellation", elapsed)
	}
}

func TestCommitLockedReturnsIfMatchMismatchOnRetargetedAncestorSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires elevated privilege on Windows")
	}
	root := t.TempDir()
	dirA := filepath.Join(root, "dirA")
	dirB := filepath.Join(root, "dirB")
	for _, d := range []string{dirA, dirB} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Put an oversized file in dirB to verify CommitLocked detects the
	// retargeted destination BEFORE opening/reading the new path.
	dirBPrefDir := filepath.Join(dirB, "sesame-street-reader")
	if err := os.MkdirAll(dirBPrefDir, 0o700); err != nil {
		t.Fatal(err)
	}
	oversized := strings.Repeat("x", maxPreferenceBytes+32)
	if err := os.WriteFile(filepath.Join(dirBPrefDir, filename), []byte(oversized), 0o600); err != nil {
		t.Fatal(err)
	}

	linkCfg := filepath.Join(root, "cfg-link")
	if err := os.Symlink(dirA, linkCfg); err != nil {
		t.Fatal(err)
	}
	env := hostenv.New(root, map[string]string{
		"HOME":            root,
		"XDG_CONFIG_HOME": linkCfg,
	})
	tokA, _, _, err := UserIfMatch(env)
	if err != nil {
		t.Fatalf("UserIfMatch: %v", err)
	}
	edit, err := NewEdit(map[string]any{"max_sentence_length": int64(18)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	pending, err := PlanUserWithIfMatch(env, edit, tokA)
	if err != nil {
		t.Fatalf("PlanUserWithIfMatch: %v", err)
	}

	lockA, err := AcquireWriteLock(filepath.Join(dirA, "sesame-street-reader", filename))
	if err != nil {
		t.Fatalf("AcquireWriteLock(dirA): %v", err)
	}
	defer func() { _ = lockA.Release() }()

	if err := os.Remove(linkCfg); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dirB, linkCfg); err != nil {
		t.Fatal(err)
	}

	if err := pending.CommitLocked(lockA); !errors.Is(err, ErrIfMatchMismatch) {
		t.Fatalf("CommitLocked after ancestor symlink retarget = %v, want ErrIfMatchMismatch", err)
	}
	if _, err := os.Stat(filepath.Join(dirA, "sesame-street-reader", filename)); !os.IsNotExist(err) {
		t.Errorf("dirA file should not have been created after retarget refusal")
	}
}
