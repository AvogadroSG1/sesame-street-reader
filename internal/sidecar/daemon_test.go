//go:build unix && !aix && !solaris

package sidecar

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func daemonTestDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "ssr-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

func daemonTestInterpreter(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fake-python")
	if err := os.WriteFile(path, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestConnectReplacesStaleSocket(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not found")
	}
	python := daemonTestInterpreter(t, `#!/usr/bin/env python3
import os, socket, sys

path = sys.argv[sys.argv.index("--serve-unix") + 1]
ready = '{"ready": true, "model": "fresh daemon"}'
with socket.socket(socket.AF_UNIX) as listener:
    listener.bind(path)
    listener.listen(1)
    listener.settimeout(2)
    print(ready, flush=True)
    try:
        conn, _ = listener.accept()
        with conn:
            conn.sendall((ready + "\n").encode())
            conn.settimeout(2)
            conn.recv(1)
    finally:
        os.unlink(path)
`)
	cfg := Config{Python: python, UseDaemon: true, SocketDir: daemonTestDir(t)}
	sockPath, _, err := daemonSocketPaths(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sockPath, []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Connect(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	fi, err := os.Lstat(sockPath)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSocket == 0 || c.Capabilities().Spacy.Model != "fresh daemon" {
		t.Fatalf("Connect left mode %v, spaCy model %q; want a replacement daemon socket", fi.Mode(), c.Capabilities().Spacy.Model)
	}
}

func TestConnectWithoutDaemonStartsSubprocess(t *testing.T) {
	cfg := fakeConfig(t, "ok")
	cfg.SocketDir = filepath.Join(t.TempDir(), "unused")
	c, err := Connect(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if c.conn != nil || c.cmd == nil {
		t.Fatal("Connect did not use the subprocess transport")
	}
	if _, err := os.Stat(cfg.SocketDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Connect touched SocketDir: stat error = %v", err)
	}
}

func TestDaemonSocketPaths(t *testing.T) {
	for _, name := range []string{"SESAME_MODEL_CACHE", "HF_HOME", "HF_HUB_CACHE", "HUGGINGFACE_HUB_CACHE"} {
		t.Setenv(name, "")
	}
	xdg := daemonTestDir(t)
	t.Setenv("XDG_RUNTIME_DIR", xdg)
	cfg := Config{Python: "/missing/python"}
	sock, lock, err := daemonSocketPaths(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(xdg, "sesame-street-reader"); filepath.Dir(sock) != want || filepath.Dir(lock) != want {
		t.Fatalf("paths = %q, %q; want directory %q", sock, lock, want)
	}
	if again, lockAgain, err := daemonSocketPaths(cfg); err != nil || sock != again || lock != lockAgain {
		t.Fatalf("paths changed without a config change: %q, %q, %v", again, lockAgain, err)
	}
	for _, name := range []string{"SESAME_MODEL_CACHE", "HF_HOME", "HF_HUB_CACHE", "HUGGINGFACE_HUB_CACHE"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, "/other/model/cache")
			otherSock, otherLock, err := daemonSocketPaths(cfg)
			if err != nil || sock == otherSock || lock == otherLock {
				t.Fatalf("changing %s did not change paths: %q, %q, %v", name, otherSock, otherLock, err)
			}
		})
	}
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(xdg, strings.Repeat("x", 80)))
	shortSock, shortLock, err := daemonSocketPaths(cfg)
	fallback := filepath.Join("/tmp", "ssr-"+strconv.Itoa(os.Getuid()))
	if err != nil || shortSock != filepath.Join(fallback, filepath.Base(sock)) || shortLock != filepath.Join(fallback, filepath.Base(lock)) {
		t.Fatalf("paths for long XDG_RUNTIME_DIR = %q, %q, %v; want same filenames under %q", shortSock, shortLock, err, fallback)
	}
}

func TestDaemonSocketPathsResolveRelativeModelCache(t *testing.T) {
	t.Setenv("SESAME_MODEL_CACHE", ".models")
	cfg := Config{Python: "/missing/python", SocketDir: daemonTestDir(t)}
	var first string
	for i := range 2 {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Chdir(t.TempDir())
			sock, _, err := daemonSocketPaths(cfg)
			if err != nil {
				t.Fatal(err)
			}
			if i == 0 {
				first = sock
			} else if sock == first {
				t.Fatalf("different working directories share daemon socket %q for a relative model cache", sock)
			}
		})
	}
}

func TestDaemonSocketPathsResolveSymlinkBeforeParentTraversal(t *testing.T) {
	baseA := daemonTestInterpreter(t, "#!/bin/sh\nexit 0\n")
	baseB := daemonTestInterpreter(t, "#!/bin/sh\nexit 0\n")
	root := t.TempDir()
	for _, dir := range []string{"bin", "actual/bin", "actual/sub"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(filepath.Join(root, "actual", "sub"), link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(baseA, filepath.Join(root, "bin", "python")); err != nil {
		t.Fatal(err)
	}
	actual := filepath.Join(root, "actual", "bin", "python")
	if err := os.Symlink(baseA, actual); err != nil {
		t.Fatal(err)
	}
	cfg := Config{Python: link + "/../bin/python", SocketDir: daemonTestDir(t)}
	first, _, err := daemonSocketPaths(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(actual); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(baseB, actual); err != nil {
		t.Fatal(err)
	}
	second, _, err := daemonSocketPaths(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatalf("retargeting the invoked interpreter did not change socket %q", first)
	}
}

func TestDaemonSocketPathsDistinguishSymlinkedVenvs(t *testing.T) {
	base := daemonTestInterpreter(t, "#!/bin/sh\nexit 0\n")
	root := t.TempDir()
	cfg := Config{SocketDir: daemonTestDir(t)}
	sockets := make([]string, 0, 2)
	for _, name := range []string{"venvA", "venvB"} {
		bin := filepath.Join(root, name, "bin")
		if err := os.MkdirAll(bin, 0o700); err != nil {
			t.Fatal(err)
		}
		cfg.Python = filepath.Join(bin, "python")
		if err := os.Symlink(base, cfg.Python); err != nil {
			t.Fatal(err)
		}
		sock, _, err := daemonSocketPaths(cfg)
		if err != nil {
			t.Fatal(err)
		}
		sockets = append(sockets, sock)
	}
	if sockets[0] == sockets[1] {
		t.Fatalf("two venvs pointing to the same interpreter share socket %q", sockets[0])
	}

	t.Setenv("PATH", filepath.Dir(cfg.Python))
	cfg.Python = "python"
	sock, _, err := daemonSocketPaths(cfg)
	if err != nil || sock != sockets[1] {
		t.Fatalf("PATH invocation got %q, %v; want the venv B socket %q", sock, err, sockets[1])
	}
}

func TestDaemonSocketPathsNormalizesRelativeDirectory(t *testing.T) {
	t.Chdir(daemonTestDir(t))
	cfg := Config{Python: "/missing/python", SocketDir: "@cache"}
	sock, lock, err := daemonSocketPaths(cfg)
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.Abs(cfg.SocketDir)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(sock) != want || filepath.Dir(lock) != want {
		t.Fatalf("paths = %q, %q; want absolute directory %q", sock, lock, want)
	}
}

func TestConnectFallsBackForNonprivateSocketDirectory(t *testing.T) {
	cfg := fakeConfig(t, "ok")
	cfg.UseDaemon = true
	cfg.SocketDir = daemonTestDir(t)
	if err := os.Chmod(cfg.SocketDir, 0o750); err != nil {
		t.Fatal(err)
	}
	c, err := Connect(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if c.conn != nil || c.cmd == nil {
		t.Fatal("Connect did not fall back to the subprocess transport")
	}
}

func TestConnectCancelsWhileWaitingForLock(t *testing.T) {
	cfg := Config{Python: "/missing/python", UseDaemon: true, SocketDir: daemonTestDir(t)}
	_, lockPath, err := daemonSocketPaths(cfg)
	if err != nil {
		t.Fatal(err)
	}
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lock.Close() })
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if _, err := Connect(ctx, cfg); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Connect while locked = %v, want deadline exceeded", err)
	}
}

func TestConnectCancelsWhileWaitingForSocketReady(t *testing.T) {
	cfg := Config{Python: "/missing/python", UseDaemon: true, SocketDir: daemonTestDir(t)}
	sockPath, _, err := daemonSocketPaths(cfg)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if _, err := Connect(ctx, cfg); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Connect waiting for socket ready line = %v, want deadline exceeded", err)
	}
}

func TestDialDaemonAllowsSlowGlinerRecovery(t *testing.T) {
	t.Parallel()

	sockPath := filepath.Join(daemonTestDir(t), "d.sock")
	listener, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	done := make(chan struct{})
	defer func() {
		cancel()
		_ = listener.Close()
		<-done
	}()
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		timer := time.NewTimer(5250 * time.Millisecond) // Exceed the old 5s cap.
		defer timer.Stop()
		select {
		case <-timer.C:
			_, _ = conn.Write([]byte("{\"ready\":true,\"model\":\"daemon\"}\n"))
		case <-ctx.Done():
		}
	}()

	c, err := dialDaemon(ctx, sockPath, Config{StartupTimeout: 9 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if got := c.Capabilities().Spacy.Model; got != "daemon" {
		t.Fatalf("dialDaemon reported model %q; want daemon", got)
	}
}

func TestConnectCancelsAndReapsDuringStartup(t *testing.T) {
	pidPath := filepath.Join(t.TempDir(), "pid")
	t.Setenv("SIDECAR_TEST_PID_PATH", pidPath)
	python := daemonTestInterpreter(t, `#!/bin/sh
printf '%s' "$$" > "$SIDECAR_TEST_PID_PATH"
exec sleep 30
`)
	cfg := Config{Python: python, UseDaemon: true, SocketDir: daemonTestDir(t)}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		c, err := Connect(ctx, cfg)
		if c != nil {
			_ = c.Close()
		}
		result <- err
	}()

	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	var pid int
	for pid <= 0 {
		select {
		case <-ctx.Done():
			t.Fatal("daemon never started")
		case <-ticker.C:
			data, _ := os.ReadFile(pidPath)
			pid, _ = strconv.Atoi(string(data))
		}
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Connect during canceled startup = %v, want canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Connect did not return promptly after cancellation")
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("daemon process %d still present after cancellation: %v", pid, err)
	}
}

func TestConnectPreservesDaemonNotReadyError(t *testing.T) {
	python := daemonTestInterpreter(t, `#!/bin/sh
printf '%s\n' '{"ready": false, "error": "no model"}'
exit 1
`)
	cfg := Config{Python: python, UseDaemon: true, SocketDir: daemonTestDir(t)}
	_, err := Connect(t.Context(), cfg)
	if err == nil || err.Error() != "the sidecar is not ready: no model" {
		t.Fatalf("Connect = %v, want the daemon's ready:false error", err)
	}
}

func TestConnectFallsBackWhenDaemonCannotBind(t *testing.T) {
	python := daemonTestInterpreter(t, `#!/bin/sh
if [ "$3" = "--serve-unix" ]; then
    printf '%s\n' '{"ready": false, "error": "bind denied", "socket_error": true}'
    exit 1
fi
printf '%s\n' '{"ready": true, "model": "stdio"}'
cat >/dev/null
`)
	cfg := Config{Python: python, UseDaemon: true, SocketDir: daemonTestDir(t)}
	c, err := Connect(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if got := c.Capabilities().Spacy.Model; got != "stdio" {
		t.Fatalf("Connect used model %q; want stdio subprocess", got)
	}
}

func TestConnectFallsBackWhenNewDaemonDropsConnection(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not found")
	}
	python := daemonTestInterpreter(t, `#!/usr/bin/env python3
import os, socket, sys

if "--serve-unix" not in sys.argv:
    print('{"ready": true, "model": "stdio"}', flush=True)
    sys.stdin.read()
    sys.exit(0)

path = sys.argv[sys.argv.index("--serve-unix") + 1]
with socket.socket(socket.AF_UNIX) as listener:
    listener.bind(path)
    listener.listen(1)
    listener.settimeout(2)
    print('{"ready": true, "model": "daemon"}', flush=True)
    try:
        conn, _ = listener.accept()
        conn.close()
    finally:
        os.unlink(path)
`)
	cfg := Config{Python: python, UseDaemon: true, SocketDir: daemonTestDir(t)}
	c, err := Connect(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if got := c.Capabilities().Spacy.Model; got != "stdio" {
		t.Fatalf("Connect used model %q; want stdio subprocess", got)
	}
}

func TestConnectReportsExitStatusAfterStartupPipeEOF(t *testing.T) {
	python := daemonTestInterpreter(t, `#!/bin/sh
exec 1>&- 2>&-
sleep 0.05
exit 7
`)
	cfg := Config{Python: python, UseDaemon: true, SocketDir: daemonTestDir(t)}
	_, err := Connect(t.Context(), cfg)
	if err == nil || !strings.Contains(err.Error(), "exit status 7") {
		t.Fatalf("Connect = %v, want the exit status after EOF", err)
	}
}

func TestConnectReportsEarlyExitWithInheritedPipes(t *testing.T) {
	python := daemonTestInterpreter(t, `#!/bin/sh
sleep 5 &
printf '%s\n' 'daemon crashed' >&2
exit 3
`)
	cfg := Config{Python: python, UseDaemon: true, SocketDir: daemonTestDir(t)}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	_, err := Connect(ctx, cfg)
	if err == nil || !strings.Contains(err.Error(), "exit status 3; stderr: daemon crashed") {
		t.Fatalf("Connect = %v, want the early crash before the context expires", err)
	}
}
