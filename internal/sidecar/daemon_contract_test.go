//go:build unix && !aix && !solaris

package sidecar_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
)

func shortSocketDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "ssr-dc-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

// writeFakeDaemonPython creates an executable script that mimics python -c <script>
// in both stdio mode and --serve-unix mode, reporting its own PID in capabilities.spacy.reason
// and recording every spawn PID into spawnLog.
func writeFakeDaemonPython(t *testing.T, spawnLog string) string {
	t.Helper()
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not found")
	}
	wrapper := filepath.Join(t.TempDir(), "fake-python")
	body := fmt.Sprintf(`#!%s
import json, os, signal, socket, sys, threading, time

log_path = %q
with open(log_path, "a", encoding="utf-8") as f:
    f.write(f"{os.getpid()}\n")

args = sys.argv[1:]
# Skip -c <embedded_script>
if len(args) >= 2 and args[0] == "-c":
    args = args[2:]

pid_str = str(os.getpid())
mode = "daemon" if "--serve-unix" in args else "stdio"
ready = {
    "ready": True,
    "model": "fake",
    "capabilities": {
        "spacy": {"available": True, "model": "fake", "reason": mode + ":pid=" + pid_str},
        "gliner": {"available": False, "model": "fake", "reason": "disabled"},
    },
}
ready_bytes = (json.dumps(ready) + "\n").encode("utf-8")

def serve_stream(rfile, wfile):
    while True:
        raw = rfile.readline()
        if not raw:
            return
        req = json.loads(raw.decode("utf-8"))
        results = [
            {
                "fragment": False,
                "t_units": [{"clauses": 1, "start": 0, "end": len(s)}],
                "action_units": 1,
                "inline_enumerations": [],
                "nsubj_span": None,
            }
            for s in req["sentences"]
        ]
        wfile.write((json.dumps({"id": req["id"], "results": results}) + "\n").encode("utf-8"))
        wfile.flush()

if "--serve-unix" not in args:
    sys.stdout.buffer.write(ready_bytes)
    sys.stdout.buffer.flush()
    serve_stream(sys.stdin.buffer, sys.stdout.buffer)
    sys.exit(0)

sock_path = args[args.index("--serve-unix") + 1]
idle = float(args[args.index("--idle-timeout") + 1]) if "--idle-timeout" in args else 60.0

try:
    os.unlink(sock_path)
except FileNotFoundError:
    pass

srv = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
old_umask = os.umask(0o177)
try:
    srv.bind(sock_path)
finally:
    os.umask(old_umask)
srv.listen(16)
sock_stat = os.lstat(sock_path)

sys.stdout.buffer.write(ready_bytes)
sys.stdout.buffer.flush()

null_fd = os.open(os.devnull, os.O_RDWR)
for fd in (0, 1, 2):
    os.dup2(null_fd, fd)
if null_fd > 2:
    os.close(null_fd)

stopping = False
def handle_sig(signum, frame):
    global stopping
    stopping = True
    try:
        srv.close()
    except OSError:
        pass

signal.signal(signal.SIGTERM, handle_sig)
signal.signal(signal.SIGINT, handle_sig)

try:
    while not stopping:
        srv.settimeout(idle)
        try:
            conn, _ = srv.accept()
        except socket.timeout:
            break
        except OSError:
            if stopping:
                break
            raise
        with conn:
            conn.settimeout(None)
            with conn.makefile("rb") as rf, conn.makefile("wb") as wf:
                wf.write(ready_bytes)
                wf.flush()
                serve_stream(rf, wf)
finally:
    try:
        srv.close()
    except OSError:
        pass
    try:
        cur = os.lstat(sock_path)
        if (cur.st_dev, cur.st_ino) == (sock_stat.st_dev, sock_stat.st_ino):
            os.unlink(sock_path)
    except OSError:
        pass
`, py, spawnLog)
	if err := os.WriteFile(wrapper, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return wrapper
}

func TestDaemonContractReuseAndIdleTimeout(t *testing.T) {
	if sidecar.DefaultIdleTimeout != 10*time.Minute {
		t.Fatalf("DefaultIdleTimeout = %v, want 10m", sidecar.DefaultIdleTimeout)
	}

	sockDir := shortSocketDir(t)
	spawnLog := filepath.Join(t.TempDir(), "spawns.log")
	py := writeFakeDaemonPython(t, spawnLog)

	cfg := sidecar.Config{
		Python:      py,
		UseDaemon:   true,
		IdleTimeout: 1 * time.Second,
		SocketDir:   sockDir,
	}

	ctx := context.Background()
	c1, err := sidecar.Connect(ctx, cfg)
	if err != nil {
		t.Fatalf("first Connect failed: %v", err)
	}
	pid1 := c1.Capabilities().Spacy.Reason
	res1, err := c1.ParseWithSpans(ctx, []string{"Hello world."}, nil, nil)
	if err != nil || len(res1) != 1 {
		t.Fatalf("first ParseWithSpans = %v, %v", res1, err)
	}
	if err := c1.Close(); err != nil {
		t.Fatalf("first Close failed: %v", err)
	}

	// Second Connect must reuse the exact same daemon PID.
	c2, err := sidecar.Connect(ctx, cfg)
	if err != nil {
		t.Fatalf("second Connect failed: %v", err)
	}
	pid2 := c2.Capabilities().Spacy.Reason
	if pid2 != pid1 {
		t.Fatalf("second Connect got %q, want same daemon %q", pid2, pid1)
	}
	res2, err := c2.ParseWithSpans(ctx, []string{"Second call."}, nil, nil)
	if err != nil || len(res2) != 1 {
		t.Fatalf("second ParseWithSpans = %v, %v", res2, err)
	}
	if err := c2.Close(); err != nil {
		t.Fatalf("second Close failed: %v", err)
	}

	spawns, err := os.ReadFile(spawnLog)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(spawns)), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected 1 daemon spawn, got %d (%v)", len(lines), lines)
	}

	// Wait for 1s idle timeout to expire and socket to disappear.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		entries, _ := os.ReadDir(sockDir)
		hasSock := false
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".sock") {
				hasSock = true
			}
		}
		if !hasSock {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("socket in %s was not removed after idle timeout", sockDir)
}

func TestDaemonContractConcurrentConnectSpawnsOneDaemon(t *testing.T) {
	sockDir := shortSocketDir(t)
	spawnLog := filepath.Join(t.TempDir(), "spawns.log")
	py := writeFakeDaemonPython(t, spawnLog)

	cfg := sidecar.Config{
		Python:      py,
		UseDaemon:   true,
		IdleTimeout: 1 * time.Second,
		SocketDir:   sockDir,
	}

	const n = 3
	var wg sync.WaitGroup
	pids := make([]string, n)
	errs := make([]error, n)
	for i := range n {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			c, err := sidecar.Connect(context.Background(), cfg)
			if err != nil {
				errs[idx] = err
				return
			}
			pids[idx] = c.Capabilities().Spacy.Reason
			_ = c.Close()
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("concurrent Connect[%d] failed: %v", i, err)
		}
	}
	for i := 1; i < n; i++ {
		if pids[i] != pids[0] {
			t.Fatalf("concurrent Connect[%d] got %q, want %q", i, pids[i], pids[0])
		}
	}
}

func TestDaemonContractModelCacheIsolationAndFallbackAndMissingPython(t *testing.T) {
	sockDir := shortSocketDir(t)
	spawnLog := filepath.Join(t.TempDir(), "spawns.log")
	py := writeFakeDaemonPython(t, spawnLog)

	// Different SESAME_MODEL_CACHE values must isolate daemons.
	t.Setenv("SESAME_MODEL_CACHE", "/tmp/cache-a")
	cfg := sidecar.Config{
		Python:      py,
		UseDaemon:   true,
		IdleTimeout: 1 * time.Second,
		SocketDir:   sockDir,
	}
	cA, err := sidecar.Connect(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Connect cache-a failed: %v", err)
	}
	pidA := cA.Capabilities().Spacy.Reason
	_ = cA.Close()

	t.Setenv("SESAME_MODEL_CACHE", "/tmp/cache-b")
	cB, err := sidecar.Connect(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Connect cache-b failed: %v", err)
	}
	pidB := cB.Capabilities().Spacy.Reason
	_ = cB.Close()
	if pidA == pidB {
		t.Fatalf("different SESAME_MODEL_CACHE values shared daemon %q", pidA)
	}

	// Symlink SocketDir under a short path must fall back transparently to Start(ctx, cfg) (stdio mode).
	parent := shortSocketDir(t)
	realDir := filepath.Join(parent, "real")
	if err := os.MkdirAll(realDir, 0o700); err != nil {
		t.Fatal(err)
	}
	symlinkDir := filepath.Join(parent, "link")
	if err := os.Symlink(realDir, symlinkDir); err != nil {
		t.Fatal(err)
	}
	cFallback, err := sidecar.Connect(context.Background(), sidecar.Config{
		Python:      py,
		UseDaemon:   true,
		IdleTimeout: 1 * time.Second,
		SocketDir:   symlinkDir,
	})
	if err != nil {
		t.Fatalf("fallback Connect with symlink SocketDir failed: %v", err)
	}
	if got := cFallback.Capabilities().Spacy.Reason; !strings.HasPrefix(got, "stdio:") {
		t.Fatalf("symlink SocketDir got %q, want stdio fallback", got)
	}
	_ = cFallback.Close()

	// Missing Python must preserve "start /nonexistent/python:" error prefix.
	_, err = sidecar.Connect(context.Background(), sidecar.Config{
		Python:    "/nonexistent/python",
		UseDaemon: true,
		SocketDir: sockDir,
	})
	if err == nil || !strings.Contains(err.Error(), "start /nonexistent/python:") {
		t.Fatalf("Connect missing python err = %v, want 'start /nonexistent/python:' prefix", err)
	}
}
