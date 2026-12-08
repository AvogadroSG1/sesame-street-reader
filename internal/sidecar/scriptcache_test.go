package sidecar

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// wantScriptName names the cache file independently of the implementation.
func wantScriptName(body []byte) string {
	sum := sha256.Sum256(body)
	return "tunits-" + hex.EncodeToString(sum[:])[:12] + ".py"
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(got)
}

func dirEntries(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir %s: %v", dir, err)
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func TestScriptCacheDirUsesAbsoluteXDGCacheHome(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", base)
	got, err := ScriptCacheDir()
	if err != nil {
		t.Fatalf("ScriptCacheDir() error = %v", err)
	}
	if want := filepath.Join(base, "sesame-street-reader", "sidecar-script"); got != want {
		t.Fatalf("ScriptCacheDir() = %q, want %q", got, want)
	}
}

func TestScriptCacheDirIgnoresRelativeXDGCacheHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", "")
	want, err := os.UserCacheDir()
	if err != nil {
		t.Fatalf("os.UserCacheDir() error = %v", err)
	}
	want = filepath.Join(want, "sesame-street-reader", "sidecar-script")

	t.Setenv("XDG_CACHE_HOME", filepath.Join("relative", "cache"))
	got, err := ScriptCacheDir()
	if err != nil {
		t.Fatalf("ScriptCacheDir() error = %v", err)
	}
	if got != want {
		t.Fatalf("ScriptCacheDir() = %q, want the user cache dir %q", got, want)
	}
}

func TestScriptCacheDirWithoutXDGCacheHomeUsesUserCacheDir(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", "")
	want, err := os.UserCacheDir()
	if err != nil {
		t.Fatalf("os.UserCacheDir() error = %v", err)
	}
	got, err := ScriptCacheDir()
	if err != nil {
		t.Fatalf("ScriptCacheDir() error = %v", err)
	}
	if want := filepath.Join(want, "sesame-street-reader", "sidecar-script"); got != want {
		t.Fatalf("ScriptCacheDir() = %q, want %q", got, want)
	}
}

func TestScriptCacheDirReportsMissingUserCacheDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Setenv("LocalAppData", "")
	}
	t.Setenv("HOME", "")
	t.Setenv("XDG_CACHE_HOME", "relative")
	_, err := ScriptCacheDir()
	if err == nil || !strings.Contains(err.Error(), "user cache directory") {
		t.Fatalf("ScriptCacheDir() error = %v, want the missing user cache directory reported", err)
	}
}

func TestEnsureScriptFileCreatesHashedFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "sidecar-script")
	body := []byte("print('hello')\n")
	path, err := ensureScriptFile(dir, body)
	if err != nil {
		t.Fatalf("ensureScriptFile() error = %v", err)
	}
	if want := filepath.Join(dir, wantScriptName(body)); path != want {
		t.Fatalf("ensureScriptFile() = %q, want %q", path, want)
	}
	if got := readFile(t, path); got != string(body) {
		t.Fatalf("cached script = %q, want %q", got, body)
	}
	if names := dirEntries(t, dir); len(names) != 1 {
		t.Fatalf("cache dir holds %v, want only the script", names)
	}
}

func TestEnsureScriptFileRepairsCorruptedFile(t *testing.T) {
	dir := t.TempDir()
	body := []byte("print('the real program')\n")
	path := filepath.Join(dir, wantScriptName(body))
	if err := os.WriteFile(path, []byte("raise SystemExit('corrupted')"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ensureScriptFile(dir, body)
	if err != nil {
		t.Fatalf("ensureScriptFile() error = %v", err)
	}
	if got != path {
		t.Fatalf("ensureScriptFile() = %q, want %q", got, path)
	}
	if content := readFile(t, path); content != string(body) {
		t.Fatalf("cached script = %q, want it repaired to %q", content, body)
	}
	if names := dirEntries(t, dir); len(names) != 1 {
		t.Fatalf("cache dir holds %v, want no temporary file left behind", names)
	}
}

func TestEnsureScriptFileRepairsTruncatedFile(t *testing.T) {
	dir := t.TempDir()
	body := []byte("print('the real program')\n")
	path := filepath.Join(dir, wantScriptName(body))
	if err := os.WriteFile(path, body[:5], 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ensureScriptFile(dir, body); err != nil {
		t.Fatalf("ensureScriptFile() error = %v", err)
	}
	if content := readFile(t, path); content != string(body) {
		t.Fatalf("cached script = %q, want it repaired to %q", content, body)
	}
}

func TestEnsureScriptFileLeavesMatchingFileAlone(t *testing.T) {
	dir := t.TempDir()
	body := []byte("print('unchanged')\n")
	path := filepath.Join(dir, wantScriptName(body))
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	if _, err := ensureScriptFile(dir, body); err != nil {
		t.Fatalf("ensureScriptFile() error = %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(old) {
		t.Fatalf("cached script was rewritten: mtime %v, want %v", info.ModTime(), old)
	}
}

func TestEnsureScriptFileKeepsOtherVersions(t *testing.T) {
	dir := t.TempDir()
	other := filepath.Join(dir, "tunits-000000000000.py")
	if err := os.WriteFile(other, []byte("old release"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ensureScriptFile(dir, []byte("new release")); err != nil {
		t.Fatalf("ensureScriptFile() error = %v", err)
	}
	if got := readFile(t, other); got != "old release" {
		t.Fatalf("other version = %q, want it kept", got)
	}
}

func TestEnsureScriptFileFailsWhenCacheDirCannotBeCreated(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(blocker, "sidecar-script")
	_, err := ensureScriptFile(dir, []byte("body"))
	if err == nil || !strings.Contains(err.Error(), "create the sidecar script cache "+dir) {
		t.Fatalf("ensureScriptFile() error = %v, want the cache dir reported", err)
	}
}

func TestEnsureScriptFileFailsWhenScriptCannotBeReplaced(t *testing.T) {
	dir := t.TempDir()
	body := []byte("body")
	path := filepath.Join(dir, wantScriptName(body))
	// A non-empty directory where the script belongs cannot be renamed over.
	if err := os.MkdirAll(filepath.Join(path, "child"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := ensureScriptFile(dir, body)
	if err == nil || !strings.Contains(err.Error(), "write the sidecar script cache "+path) {
		t.Fatalf("ensureScriptFile() error = %v, want the write failure reported", err)
	}
	if names := dirEntries(t, dir); len(names) != 1 {
		t.Fatalf("cache dir holds %v, want the temporary file removed", names)
	}
}

func TestEnsureScriptFileFailsWhenCacheDirIsReadOnly(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("directory permissions do not stop this user from writing")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	_, err := ensureScriptFile(dir, []byte("body"))
	if err == nil || !strings.Contains(err.Error(), "write the sidecar script cache") {
		t.Fatalf("ensureScriptFile() error = %v, want the write failure reported", err)
	}
}

func TestStartRunsTheCachedScript(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", base)
	c := startFake(t, "report-script")
	want := filepath.Join(base, "sesame-street-reader", "sidecar-script", wantScriptName([]byte(script)))
	if got := c.Capabilities().Spacy.Model; got != want {
		t.Fatalf("the sidecar ran %q, want the cached script %q", got, want)
	}
	if got := readFile(t, want); got != script {
		t.Fatalf("the cached script differs from the embedded one (%d bytes, want %d)", len(got), len(script))
	}
}

// unusableScriptCache points XDG_CACHE_HOME at a regular file.
func unusableScriptCache(t *testing.T) {
	t.Helper()
	blocker := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CACHE_HOME", blocker)
}

func TestStartReportsAnUnusableScriptCacheOnWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("macOS and Linux fall back to python -c")
	}
	cfg := fakeConfig(t, "ok")
	unusableScriptCache(t)
	c, err := Start(context.Background(), cfg)
	if err == nil {
		_ = c.Close()
		t.Fatal("Start() error = nil, want the script cache failure")
	}
	if !strings.Contains(err.Error(), "sidecar script cache") {
		t.Fatalf("Start() error = %v, want the script cache named", err)
	}
}

func TestStartFallsBackToInlineScriptWhenTheCacheIsUnusable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the program is longer than the Windows command line allows")
	}
	cfg := fakeConfig(t, "report-script")
	unusableScriptCache(t)
	c, err := Start(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Start() error = %v, want the python -c fallback", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if got := c.Capabilities().Spacy.Model; got != "-c" {
		t.Fatalf("the sidecar's first argument = %q, want -c", got)
	}
}

func TestLaunchArgs(t *testing.T) {
	cacheErr := errors.New("no cache")
	if got, err := launchArgs("p.py", nil, "windows"); err != nil || len(got) != 1 || got[0] != "p.py" {
		t.Fatalf("launchArgs(usable cache) = %v, %v, want [p.py]", got, err)
	}
	if got, err := launchArgs("", cacheErr, "linux"); err != nil || len(got) != 2 || got[0] != "-c" || got[1] != script {
		t.Fatalf("launchArgs(linux, unusable cache) = %d args, %v, want -c and the program", len(got), err)
	}
	if got, err := launchArgs("", cacheErr, "windows"); !errors.Is(err, cacheErr) || got != nil {
		t.Fatalf("launchArgs(windows, unusable cache) = %v, %v, want the cache error", got, err)
	}
}

func TestJobFallbackErrIsNilWhenTheProcessTreeIsContained(t *testing.T) {
	c := startFake(t, "ok")
	if err := c.JobFallbackErr(); err != nil {
		t.Fatalf("JobFallbackErr() = %v, want nil", err)
	}
}

func TestEnsureScriptFileReplacesASymlinkWithTheRightContent(t *testing.T) {
	dir := t.TempDir()
	body := []byte("print('linked')\n")
	elsewhere := filepath.Join(t.TempDir(), "elsewhere.py")
	if err := os.WriteFile(elsewhere, body, 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, wantScriptName(body))
	if err := os.Symlink(elsewhere, path); err != nil {
		t.Skipf("cannot create a symlink here: %v", err)
	}
	if _, err := ensureScriptFile(dir, body); err != nil {
		t.Fatalf("ensureScriptFile() error = %v", err)
	}
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("cached script mode = %v, want a regular file in place of the symlink", info.Mode())
	}
	if got := readFile(t, path); got != string(body) {
		t.Fatalf("cached script = %q, want %q", got, body)
	}
	if got := readFile(t, elsewhere); got != string(body) {
		t.Fatalf("symlink target = %q, want it untouched", got)
	}
}

func TestEnsureScriptFileReplacesALongerFileWithTheSamePrefix(t *testing.T) {
	dir := t.TempDir()
	body := []byte("print('x')\n")
	path := filepath.Join(dir, wantScriptName(body))
	if err := os.WriteFile(path, append(append([]byte{}, body...), "extra"...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ensureScriptFile(dir, body); err != nil {
		t.Fatalf("ensureScriptFile() error = %v", err)
	}
	if got := readFile(t, path); got != string(body) {
		t.Fatalf("cached script = %q, want %q", got, body)
	}
}
