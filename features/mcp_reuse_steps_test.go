package features

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/cucumber/godog"

	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
)

// recordingPython is the managed interpreter of a reuse scenario. It writes the
// process id and arguments of every start to a log, then becomes the real
// Sidecar, so the log counts exactly the workers that started.
const recordingPython = `#!/bin/sh
echo "$$ $*" >> '%s'
exec '%s' "$@"
`

func registerMCPReuseSteps(sc *godog.ScenarioContext, w *world) {
	sc.Step(`^the managed Sidecar interpreter is the real Sidecar and records each start$`, w.managedInterpreterRecords)
	sc.Step(`^the Sidecar was started (\d+) times? as a (daemon|private child)$`, w.reuseStarted)
	sc.Step(`^the Sidecar was started (\d+) times?$`, func(n int) error { return w.sidecarStartedCount(n, "") })
	sc.Step(`^a sidecar install is running at the data directory$`, w.installRunning)
	sc.Step(`^the sidecar install finishes and publishes a new revision$`, w.installFinishes)
	sc.Step(`^a repair publishes a new revision at the data directory$`, w.repairPublishes)
	sc.Step(`^the private Sidecar child (is|is no longer) running$`, w.privateChildRunning)
	sc.Step(`^the Sidecar daemon is still running$`, w.daemonStillRunning)
}

func (w *world) startLog() string {
	return filepath.Join(filepath.Dir(w.work), "sidecar-starts.log")
}

func (w *world) managedInterpreterRecords() error {
	python, err := w.realSidecarEnv()
	if err != nil {
		return err
	}
	target := filepath.Join(w.sidecarRoot(), "sidecar", ".venv", "bin", "python")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, []byte(fmt.Sprintf(recordingPython, w.startLog(), python)), 0o755)
}

// starts returns the logged starts as process id and arguments.
func (w *world) starts() (pids []int, args []string) {
	data, _ := os.ReadFile(w.startLog())
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		pid, rest, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		n, err := strconv.Atoi(pid)
		if err != nil {
			continue
		}
		pids, args = append(pids, n), append(args, rest)
	}
	return pids, args
}

func (w *world) reuseStarted(n int, kind string) error { return w.sidecarStartedCount(n, kind) }

func (w *world) sidecarStartedCount(want int, kind string) error {
	// A start is logged before the ready line, which a result waits for, so no
	// wait is needed. A short pause lets a stray extra start show up.
	time.Sleep(200 * time.Millisecond)
	_, args := w.starts()
	got := 0
	for _, a := range args {
		daemon := strings.Contains(a, "--serve-unix")
		if kind == "" || (kind == "daemon") == daemon {
			got++
		}
	}
	if got != want {
		return fmt.Errorf("the Sidecar started %d times (%s), want %d:\n%s", got, kind, want, strings.Join(args, "\n"))
	}
	if kind != "" && len(args) != got {
		return fmt.Errorf("the Sidecar also started as the other kind: %v", args)
	}
	return nil
}

func (w *world) installRunning() error {
	root := w.sidecarRoot()
	run, err := sidecarsetup.Begin(root)
	if err != nil {
		return err
	}
	w.installRun = run
	w.cleanups = append(w.cleanups, func() {
		if w.installRun != nil {
			w.installRun.Finish(errors.New("scenario ended"))
			w.installRun = nil
		}
	})
	return nil
}

func (w *world) installFinishes() error {
	if w.installRun == nil {
		return errors.New("no install is running")
	}
	run := w.installRun
	w.installRun = nil
	return run.Complete(nil)
}

func (w *world) repairPublishes() error {
	if err := w.installRunning(); err != nil {
		return err
	}
	return w.installFinishes()
}

func (w *world) privateChildRunning(state string) error {
	pids, args := w.starts()
	for i, a := range args {
		if strings.Contains(a, "--serve-unix") {
			continue
		}
		want := state == "is"
		deadline := time.Now().Add(15 * time.Second)
		for processAlive(pids[i]) != want && time.Now().Before(deadline) {
			time.Sleep(25 * time.Millisecond)
		}
		if processAlive(pids[i]) != want {
			return fmt.Errorf("the private Sidecar child %d: running = %v, want %v", pids[i], !want, want)
		}
		return nil
	}
	return errors.New("no private Sidecar child was started")
}

// daemonStillRunning checks the newest daemon, the one the server last used. An
// older daemon, left by an earlier revision, expires on its own idle timer.
func (w *world) daemonStillRunning() error {
	pids, args := w.starts()
	for i := len(args) - 1; i >= 0; i-- {
		if strings.Contains(args[i], "--serve-unix") {
			if !processAlive(pids[i]) {
				return fmt.Errorf("the shared daemon %d stopped with the server", pids[i])
			}
			return nil
		}
	}
	return errors.New("no daemon was started")
}
