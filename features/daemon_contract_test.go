//go:build unix && !aix && !solaris

package features

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/tidwall/gjson"
)

func runBuiltCogload(t *testing.T, extraEnv []string, args ...string) (string, time.Duration) {
	t.Helper()
	cmd := exec.Command(binary, append([]string{"cogload"}, args...)...)
	cmd.Env = append(os.Environ(), extraEnv...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	start := time.Now()
	err := cmd.Run()
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("cogload %v failed (%v): stderr=%s", args, err, stderr.String())
	}
	return stdout.String(), elapsed
}

func TestCogloadDaemonParityAndWarmSpeedup(t *testing.T) {
	if os.Getenv("SESAME_SIDECAR_PYTHON") == "" {
		t.Skip("SESAME_SIDECAR_PYTHON not set")
	}
	// Isolate the test daemon in a private short XDG_RUNTIME_DIR so we never
	// collide with a user's existing daemon in /tmp/ssr-<uid>.
	xdgDir, err := os.MkdirTemp("/tmp", "ssr-xdg-*")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(xdgDir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(xdgDir) })

	daemonEnv := []string{
		"XDG_RUNTIME_DIR=" + xdgDir,
		"SESAME_SIDECAR_NO_DAEMON=",
		"SESAME_SIDECAR_IDLE_TIMEOUT=5",
	}

	smallDoc := filepath.Join("..", "testdata", "l2sca", "01-architecture-decision.md")
	largeDoc := filepath.Join("..", "docs", "cognitive-load-metrics-reference.md")

	// Baseline direct stdio outputs (no daemon).
	smallStdio, smallCold := runBuiltCogload(t, []string{"SESAME_SIDECAR_NO_DAEMON=1"}, "--json", smallDoc)
	largeStdio, largeCold := runBuiltCogload(t, []string{"SESAME_SIDECAR_NO_DAEMON=1"}, "--json", largeDoc)

	// Run 1 spawns the isolated daemon; Run 2 reuses it warm.
	smallDaemon1, smallSpawn := runBuiltCogload(t, daemonEnv, "--json", smallDoc)
	if smallDaemon1 != smallStdio {
		t.Fatalf("daemon run 1 JSON differs from stdio JSON on %s", smallDoc)
	}

	smallDaemon2, smallWarm := runBuiltCogload(t, daemonEnv, "--json", smallDoc)
	if smallDaemon2 != smallStdio {
		t.Fatalf("daemon run 2 JSON differs from stdio JSON on %s", smallDoc)
	}

	largeDaemon, largeWarm := runBuiltCogload(t, daemonEnv, "--json", largeDoc)
	if largeDaemon != largeStdio {
		t.Fatalf("daemon warm JSON differs from stdio JSON on %s", largeDoc)
	}

	// Target: >=75% reduction from 8.33s baseline (<= 2.08s) on 01-architecture-decision.md.
	const maxWarmDuration = 2080 * time.Millisecond
	if smallWarm > maxWarmDuration {
		t.Fatalf("warm daemon cogload took %v, want <= %v (cold NO_DAEMON=%v, daemon-spawn=%v)", smallWarm, maxWarmDuration, smallCold, smallSpawn)
	}
	t.Logf("01-architecture-decision.md: NO_DAEMON=%v, daemon-spawn=%v, daemon-warm=%v", smallCold, smallSpawn, smallWarm)
	t.Logf("cognitive-load-metrics-reference.md: NO_DAEMON=%v, daemon-warm=%v", largeCold, largeWarm)
}

func TestCogloadDaemonEnvControls(t *testing.T) {
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not found")
	}
	// Keep the socket path short and isolate this daemon from all other tests.
	runtimeDir, err := os.MkdirTemp("/tmp", "ssr-env-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(runtimeDir) })
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	argsLog := filepath.Join(t.TempDir(), "args.log")
	requestsLog := filepath.Join(t.TempDir(), "requests.log")
	pidFile := filepath.Join(runtimeDir, "daemon.pid")
	t.Cleanup(func() {
		raw, err := os.ReadFile(pidFile)
		if errors.Is(err, os.ErrNotExist) {
			return
		}
		if err != nil {
			t.Error(err)
			return
		}
		pid, err := strconv.Atoi(string(raw))
		if err != nil || pid <= 1 {
			t.Errorf("invalid fake daemon PID: %q", raw)
			return
		}
		proc, err := os.FindProcess(pid)
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = proc.Release() }()
		if err := proc.Signal(syscall.SIGTERM); err != nil && !errors.Is(err, os.ErrProcessDone) {
			t.Errorf("stop fake daemon: %v", err)
		}
	})
	wrapper := filepath.Join(t.TempDir(), "fake-python")
	body := fmt.Sprintf(`#!%s
import json, os, signal, socket, sys

args = sys.argv[1:]
if len(args) >= 2 and args[0] == "-c":
    args = args[2:]

with open(%q, "a", encoding="utf-8") as f:
    f.write(json.dumps(args) + "\n")

ready = {
    "ready": True,
    "model": "fake",
    "capabilities": {
        "spacy": {"available": True, "model": "fake"},
        "gliner": {"available": False, "model": "fake", "reason": "disabled"},
    },
}
ready_bytes = (json.dumps(ready) + "\n").encode("utf-8")

def serve_stream(rf, wf, idle=None):
    while True:
        raw = rf.readline()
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
        if idle is not None:
            with open(%q, "a", encoding="utf-8") as f:
                f.write(f"{idle}\n")
        wf.write((json.dumps({"id": req["id"], "results": results}) + "\n").encode("utf-8"))
        wf.flush()

if "--serve-unix" not in args:
    sys.stdout.buffer.write(ready_bytes)
    sys.stdout.buffer.flush()
    serve_stream(sys.stdin.buffer, sys.stdout.buffer)
    sys.exit(0)

sock_path = args[args.index("--serve-unix") + 1]
idle = float(args[args.index("--idle-timeout") + 1]) if "--idle-timeout" in args else 60.0
pid_file = %q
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
signal.signal(signal.SIGTERM, lambda signum, frame: sys.exit(0))
try:
    with open(pid_file, "w", encoding="utf-8") as f:
        f.write(str(os.getpid()))
    sys.stdout.buffer.write(ready_bytes)
    sys.stdout.buffer.flush()
    null_fd = os.open(os.devnull, os.O_RDWR)
    for fd in (0, 1, 2):
        os.dup2(null_fd, fd)
    if null_fd > 2:
        os.close(null_fd)
    srv.settimeout(idle)
    while True:
        try:
            conn, _ = srv.accept()
        except socket.timeout:
            break
        with conn:
            conn.settimeout(None)
            with conn.makefile("rb") as rf, conn.makefile("wb") as wf:
                wf.write(ready_bytes)
                wf.flush()
                serve_stream(rf, wf, idle)
finally:
    srv.close()
    for path in (pid_file, sock_path):
        try:
            os.unlink(path)
        except FileNotFoundError:
            pass
`, py, argsLog, requestsLog, pidFile)
	if err := os.WriteFile(wrapper, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	doc := filepath.Join(t.TempDir(), "doc.md")
	if err := os.WriteFile(doc, []byte("The cache warms quickly.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. SESAME_SIDECAR_NO_DAEMON=1 must invoke stdio mode (no --serve-unix).
	runBuiltCogload(t, []string{
		"SESAME_SIDECAR_PYTHON=" + wrapper,
		"SESAME_SIDECAR_NO_DAEMON=1",
	}, "--json", doc)

	// 2. Launch with a generous timeout, then reuse the daemon with a shorter override.
	runDaemon := func(timeout string) {
		t.Helper()
		out, _ := runBuiltCogload(t, []string{
			"SESAME_SIDECAR_PYTHON=" + wrapper,
			"SESAME_SIDECAR_NO_DAEMON=",
			"SESAME_SIDECAR_IDLE_TIMEOUT=" + timeout,
		}, "--json", doc)
		if status := gjson.Get(out, "document.mean_t_unit_length.status").String(); status != "ok" {
			t.Fatalf("daemon invocation with timeout %s: mean T-Unit length status = %q, want ok\n%s", timeout, status, out)
		}
	}
	runDaemon("15s")
	runDaemon("1s")

	raw, err := os.ReadFile(argsLog)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 python invocations after warm reuse, got %d:\n%s", len(lines), raw)
	}
	if strings.Contains(lines[0], "--serve-unix") {
		t.Fatalf("SESAME_SIDECAR_NO_DAEMON=1 unexpectedly passed --serve-unix: %s", lines[0])
	}
	if !strings.Contains(lines[1], "--serve-unix") || !strings.Contains(lines[1], `"--idle-timeout", "15"`) {
		t.Fatalf("daemon mode did not pass --serve-unix and --idle-timeout 15: %s", lines[1])
	}

	raw, err = os.ReadFile(requestsLog)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(raw), "15.0\n15.0\n"; got != want {
		t.Fatalf("daemon request timeouts = %q, want %q", got, want)
	}
}
