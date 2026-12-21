package syntaxsidecar_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
)

const document = "# Title\n\nThe reviewer reads every sentence carefully. Short one.\n"

// managedRoot installs a stand-in interpreter under a temporary data directory
// and returns the Sidecar root and an environment that resolves to it.
func managedRoot(t *testing.T) (string, hostenv.Env) {
	t.Helper()
	data := t.TempDir()
	root := filepath.Join(data, "sesame-street-reader")
	python := syntaxsidecar.VenvPythonFor(syntaxsidecar.GOOS, filepath.Join(root, "sidecar", ".venv"))
	if err := os.MkdirAll(filepath.Dir(python), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(python, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	return root, hostenv.New(data, map[string]string{"XDG_DATA_HOME": data, "LOCALAPPDATA": data})
}

// analyze runs the analyzer with the option Start returned.
func analyze(t *testing.T, ctx context.Context, opts syntaxsidecar.Options) (cogload.Report, error) {
	t.Helper()
	option, stop := syntaxsidecar.Start(ctx, opts)
	defer stop()
	return cogload.New(option).Analyze(ctx, []byte(document))
}

func TestStartNeverStartsAWorkerWhileAnInstallerOwnsTheRoot(t *testing.T) {
	for name, reuse := range map[string]*syntaxsidecar.Reuse{"cli": nil, "mcp": newReuse(&fakeClock{})} {
		t.Run(name, func(t *testing.T) {
			if reuse != nil {
				defer reuse.Close()
			}
			root, env := managedRoot(t)
			run, err := sidecarsetup.Begin(root)
			if err != nil {
				t.Fatal(err)
			}
			defer run.Finish(nil)
			p := newPool(t, false)
			report, err := analyze(t, context.Background(), syntaxsidecar.Options{Env: env, Connect: p.Connect, Reuse: reuse})
			if err != nil {
				t.Fatal(err)
			}
			if p.Connections() != 0 {
				t.Fatal("a Sidecar was dialled or started during setup at that root")
			}
			if reason := report.MeanTUnitLength.Reason; !strings.Contains(reason, "installed or repaired") {
				t.Fatalf("the syntax metrics say %q, want the setup reason", reason)
			}
			if report.Words == 0 {
				t.Fatal("the Go metrics were lost")
			}
		})
	}
}

func TestCLIAndMCPPutTheSameManagedRevisionInTheDaemonKey(t *testing.T) {
	root, env := managedRoot(t)
	for i := 0; i < 2; i++ { // two published installs: revision 2
		run, err := sidecarsetup.Begin(root)
		if err != nil {
			t.Fatal(err)
		}
		if err := run.Complete(nil); err != nil {
			t.Fatal(err)
		}
	}
	reuse := newReuse(&fakeClock{})
	defer reuse.Close()
	var revisions []string
	var mu sync.Mutex
	p := newPool(t, false)
	connect := func(ctx context.Context, cfg sidecar.Config) (syntaxsidecar.Client, error) {
		mu.Lock()
		revisions = append(revisions, cfg.Revision)
		mu.Unlock()
		return p.Connect(ctx, cfg)
	}
	for _, r := range []*syntaxsidecar.Reuse{nil, reuse} {
		if _, err := analyze(t, context.Background(), syntaxsidecar.Options{Env: env, Connect: connect, Reuse: r}); err != nil {
			t.Fatal(err)
		}
	}
	if len(revisions) != 2 || revisions[0] != "2" || revisions[1] != "2" {
		t.Fatalf("revisions passed to the daemon key = %q, want 2 from both CLI and MCP", revisions)
	}
}

func TestALegacyRootAndAnOverrideShareTheEmptyRevision(t *testing.T) {
	root, env := managedRoot(t)
	var seen []string
	p := newPool(t, false)
	connect := func(ctx context.Context, cfg sidecar.Config) (syntaxsidecar.Client, error) {
		seen = append(seen, cfg.Revision)
		return p.Connect(ctx, cfg)
	}
	if _, err := analyze(t, context.Background(), syntaxsidecar.Options{Env: env, Connect: connect}); err != nil {
		t.Fatal(err)
	}
	run, err := sidecarsetup.Begin(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := run.Complete(nil); err != nil {
		t.Fatal(err)
	}
	override := env.With(syntaxsidecar.PythonEnv, filepath.Join(t.TempDir(), "python"))
	if _, err := analyze(t, context.Background(), syntaxsidecar.Options{Env: override, Connect: connect}); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 || seen[0] != "" || seen[1] != "" {
		t.Fatalf("revisions = %q, want empty for a legacy root and for an override", seen)
	}
}

func TestAWorkerBlocksTheInstallerUntilItsReadyHandshakeEnds(t *testing.T) {
	root, env := managedRoot(t)
	began := make(chan error, 1)
	var run *sidecarsetup.Run
	p := newPool(t, false)
	connect := func(ctx context.Context, cfg sidecar.Config) (syntaxsidecar.Client, error) {
		go func() {
			var err error
			run, err = sidecarsetup.Begin(root)
			began <- err
		}()
		waitFor(t, "the installer to claim the root", func() bool {
			snap, err := sidecarsetup.Status(root)
			return err == nil && snap.Live
		})
		select {
		case err := <-began:
			t.Errorf("the installer mutated the root during a worker's ready handshake (%v)", err)
		default:
		}
		return p.Connect(ctx, cfg)
	}
	if _, err := analyze(t, context.Background(), syntaxsidecar.Options{Env: env, Connect: connect}); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-began:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the installer never proceeded after the worker was ready")
	}
	run.Finish(nil)
}

func TestACallThatCannotGetItsTurnReturnsGoMetricsWithABusyReason(t *testing.T) {
	_, env := managedRoot(t)
	clock := &fakeClock{}
	reuse := newReuse(clock)
	defer reuse.Close()
	p := newPool(t, true)
	hold := mustAcquire(t, reuse, target(p, ""))
	defer func() { _ = hold.Close() }()

	type result struct {
		report cogload.Report
		err    error
	}
	done := make(chan result, 1)
	go func() {
		report, err := analyze(t, context.Background(), syntaxsidecar.Options{Env: env, Connect: p.Connect, Reuse: reuse})
		done <- result{report, err}
	}()
	waitFor(t, "the measurement to queue", func() bool { return clock.Made() == 1 })
	clock.Advance(25 * time.Second)
	select {
	case got := <-done:
		if got.err != nil {
			t.Fatal(got.err)
		}
		reason := got.report.MeanTUnitLength.Reason
		if !strings.Contains(reason, "busy") || strings.Contains(reason, "failed") {
			t.Fatalf("reason = %q, want a busy reason", reason)
		}
		if got.report.Words == 0 {
			t.Fatal("the Go metrics were lost")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the measurement never returned")
	}
	if p.Connections() != 1 {
		t.Fatalf("connections = %d, want only the active call's", p.Connections())
	}
}

func TestOneReuseServesSuccessiveMeasurementsFromOneWarmWorker(t *testing.T) {
	_, env := managedRoot(t)
	reuse := newReuse(&fakeClock{})
	defer reuse.Close()
	p := newPool(t, true)
	for i := 0; i < 2; i++ {
		if _, err := analyze(t, context.Background(), syntaxsidecar.Options{Env: env, Connect: p.Connect, Reuse: reuse}); err != nil {
			t.Fatal(err)
		}
	}
	if p.Connections() != 1 {
		t.Fatalf("connections = %d, want one worker for two measurements", p.Connections())
	}
	if got := len(p.Worker(0).Batches()); got < 2 {
		t.Fatalf("the worker saw %d batches, want the Document measured again on each call", got)
	}
}

// A measurement that waited in the queue while a repair published a new managed
// revision must use that revision, not the one it read before it queued.
func TestAQueuedMeasurementRereadsTheManagedRevisionWhenAdmitted(t *testing.T) {
	root, env := managedRoot(t)
	clock := &fakeClock{}
	reuse := newReuse(clock)
	defer reuse.Close()
	p := newPool(t, true)
	hold := mustAcquire(t, reuse, target(p, ""))

	var mu sync.Mutex
	var revisions []string
	connect := func(ctx context.Context, cfg sidecar.Config) (syntaxsidecar.Client, error) {
		mu.Lock()
		revisions = append(revisions, cfg.Revision)
		mu.Unlock()
		return p.Connect(ctx, cfg)
	}
	done := make(chan error, 1)
	go func() {
		_, err := analyze(t, context.Background(), syntaxsidecar.Options{Env: env, Connect: connect, Reuse: reuse})
		done <- err
	}()
	waitFor(t, "the measurement to queue", func() bool { return clock.Made() == 1 })
	// A repair finishes during the wait.
	run, err := sidecarsetup.Begin(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := run.Complete(nil); err != nil {
		t.Fatal(err)
	}
	_ = hold.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the measurement never returned")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(revisions) != 1 || revisions[0] != "1" {
		t.Fatalf("connected with revisions %q, want one worker for the repaired revision 1", revisions)
	}
}
