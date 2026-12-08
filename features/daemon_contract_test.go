//go:build unix && !aix && !solaris

package features

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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

	// Every run starts the interpreter through a wrapper that records the
	// launch and then runs the real one. A run that the warm daemon serves
	// launches no interpreter, so the log shows how each run was routed.
	launchLog := filepath.Join(t.TempDir(), "launches.log")
	wrapper := filepath.Join(t.TempDir(), "logging-python")
	script := fmt.Sprintf(`#!/bin/sh
mode=stdio
for arg in "$@"; do
  if [ "$arg" = "--serve-unix" ]; then mode=daemon; fi
done
echo "$mode" >> %q
exec %q "$@"
`, launchLog, os.Getenv("SESAME_SIDECAR_PYTHON"))
	if err := os.WriteFile(wrapper, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	launches := func() string {
		raw, err := os.ReadFile(launchLog)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		return strings.Join(strings.Fields(string(raw)), ",")
	}

	stdioEnv := []string{"SESAME_SIDECAR_PYTHON=" + wrapper, "SESAME_SIDECAR_NO_DAEMON=1"}
	daemonEnv := []string{
		"SESAME_SIDECAR_PYTHON=" + wrapper,
		"XDG_RUNTIME_DIR=" + xdgDir,
		"SESAME_SIDECAR_NO_DAEMON=",
		"SESAME_SIDECAR_IDLE_TIMEOUT=5",
	}

	smallDoc := filepath.Join("..", "testdata", "l2sca", "01-architecture-decision.md")
	largeDoc := filepath.Join("..", "docs", "cognitive-load-metrics-reference.md")

	// Baseline direct stdio outputs (no daemon).
	smallStdio, smallCold := runBuiltCogload(t, stdioEnv, "--json", smallDoc)
	largeStdio, largeCold := runBuiltCogload(t, stdioEnv, "--json", largeDoc)

	// The Sidecar must really have parsed. Without this, a Sidecar that cannot
	// start gives the same degraded JSON on every run, quickly, and both the
	// parity and the speed checks below would pass on it.
	for _, doc := range []struct{ name, json string }{{smallDoc, smallStdio}, {largeDoc, largeStdio}} {
		for _, metric := range []string{"mean_t_unit_length", "entity_layer_churn"} {
			path := "document." + metric + ".status"
			if got := gjson.Get(doc.json, path).String(); got != "ok" {
				t.Fatalf("%s: %s = %q, want \"ok\"; the Sidecar did not parse, so there is nothing to compare or time", doc.name, path, got)
			}
		}
	}

	// Run 1 spawns the isolated daemon; Run 2 reuses it warm.
	smallDaemon1, smallSpawn := runBuiltCogload(t, daemonEnv, "--json", smallDoc)
	if smallDaemon1 != smallStdio {
		t.Fatalf("daemon run 1 JSON differs from stdio JSON on %s", smallDoc)
	}
	const launchesBeforeWarm = "stdio,stdio,daemon"
	if got := launches(); got != launchesBeforeWarm {
		t.Fatalf("interpreter launches = %q, want %q: two stdio baselines, then one daemon", got, launchesBeforeWarm)
	}

	smallDaemon2, firstWarm := runBuiltCogload(t, daemonEnv, "--json", smallDoc)
	if smallDaemon2 != smallStdio {
		t.Fatalf("daemon run 2 JSON differs from stdio JSON on %s", smallDoc)
	}

	largeDaemon, largeWarm := runBuiltCogload(t, daemonEnv, "--json", largeDoc)
	if largeDaemon != largeStdio {
		t.Fatalf("daemon warm JSON differs from stdio JSON on %s", largeDoc)
	}

	// Benchmark conditions for the ADR 0003 target (>=75% reduction from the
	// 8.33s baseline, so <= 2.08s on 01-architecture-decision.md): the isolated
	// daemon is already warm from the runs above, the samples run one after
	// another with nothing else started by this test, and the median of
	// warmSamples runs is compared, so one slow run on a busy machine does not
	// decide the result.
	const (
		maxWarmDuration = 2080 * time.Millisecond
		warmSamples     = 5
	)
	samples := []time.Duration{firstWarm}
	for len(samples) < warmSamples {
		out, elapsed := runBuiltCogload(t, daemonEnv, "--json", smallDoc)
		if out != smallStdio {
			t.Fatalf("warm sample %d JSON differs from stdio JSON on %s", len(samples)+1, smallDoc)
		}
		samples = append(samples, elapsed)
	}

	// Every warm run above must have been served by the daemon run 1 spawned.
	// A run that fell back to stdio, or started a second daemon, launches an
	// interpreter and is not a warm run, however fast the others were.
	if got := launches(); got != launchesBeforeWarm {
		t.Fatalf("interpreter launches = %q, want still %q: a warm run did not use the running daemon", got, launchesBeforeWarm)
	}

	sorted := slices.Clone(samples)
	slices.Sort(sorted)
	median := sorted[len(sorted)/2]
	t.Logf("01-architecture-decision.md: NO_DAEMON=%v, daemon-spawn=%v, daemon-warm samples=%v, median=%v", smallCold, smallSpawn, samples, median)
	t.Logf("cognitive-load-metrics-reference.md: NO_DAEMON=%v, daemon-warm=%v", largeCold, largeWarm)
	// ADR 0003's amendment: CI never gates this latency. Shared runners are
	// slower than the hardware the 2.08s target was measured on, so CI keeps
	// the parity and daemon-reuse checks above and only logs the timings.
	if os.Getenv("CI") != "" {
		t.Logf("CI is set: not gating the warm median against %v", maxWarmDuration)
		return
	}
	if median > maxWarmDuration {
		t.Fatalf("median warm daemon cogload took %v over %d samples %v, want <= %v (cold NO_DAEMON=%v, daemon-spawn=%v)",
			median, warmSamples, samples, maxWarmDuration, smallCold, smallSpawn)
	}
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
