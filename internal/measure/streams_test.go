package measure_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
	"github.com/AvogadroSG1/sesame-street-reader/internal/settings"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
)

// processStreams replaces the process stdin, stdout and stderr with pipes. The
// returned function restores them and returns what was written to stdout and
// stderr, and what is left unread on stdin.
func processStreams(t *testing.T, stdin string) func() (stdout, stderr, unreadStdin string) {
	t.Helper()
	inR, inW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := inW.WriteString(stdin); err != nil {
		t.Fatal(err)
	}
	oldIn, oldOut, oldErr := os.Stdin, os.Stdout, os.Stderr
	os.Stdin, os.Stdout, os.Stderr = inR, outW, errW
	restored := false
	restore := func() {
		if restored {
			return
		}
		restored = true
		os.Stdin, os.Stdout, os.Stderr = oldIn, oldOut, oldErr
	}
	t.Cleanup(restore)
	return func() (string, string, string) {
		restore()
		_ = outW.Close()
		_ = errW.Close()
		_ = inW.Close()
		read := func(r *os.File) string {
			data, _ := io.ReadAll(r)
			return string(data)
		}
		return read(outR), read(errR), read(inR)
	}
}

type failingCloseClient struct{}

func (failingCloseClient) ParseWithSpans(_ context.Context, sentences []string, _, _ [][]sidecar.Span) ([]sidecar.Result, error) {
	return make([]sidecar.Result, len(sentences)), nil
}
func (failingCloseClient) Capabilities() sidecar.Capabilities { return sidecar.Capabilities{} }
func (failingCloseClient) Close() error                       { return errors.New("close failed") }

// A library call must not read the process stdin or write the process stdout or
// stderr: under MCP stdio the first is the request stream and the second the
// response stream. The sidecar's warning goes to the writer the caller gave.
func TestLibraryCallsNeverTouchTheProcessStreams(t *testing.T) {
	root, env := fixture(t)
	env = env.With("SESAME_SIDECAR_PYTHON", "fake-python")
	doc := filepath.Join(root, "project", "doc.md")
	source, _ := os.ReadFile(doc)
	var warn bytes.Buffer
	finish := processStreams(t, "UNREAD-REQUEST")

	result, err := measure.Measure(context.Background(), measure.Options{
		Env:  env,
		Warn: &warn,
		Connect: func(context.Context, sidecar.Config) (syntaxsidecar.Client, error) {
			return failingCloseClient{}, nil
		},
	}, measure.Input{Path: doc, Source: source})
	if err != nil {
		t.Fatalf("Measure: %v", err)
	}
	var payload bytes.Buffer
	if err := measure.WriteJSON(&payload, measure.BuildPayload(result.Report, result.Sets, result.Preferences)); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	values, err := settings.TargetValues(env, doc, false)
	if err != nil {
		t.Fatalf("TargetValues: %v", err)
	}
	if err := settings.WriteTargetValuesJSON(&payload, values); err != nil {
		t.Fatalf("WriteTargetValuesJSON: %v", err)
	}
	sets, err := settings.VocabularySets(env, filepath.Join(root, "project"))
	if err != nil {
		t.Fatalf("VocabularySets: %v", err)
	}
	if err := settings.WriteVocabularySetsJSON(&payload, sets); err != nil {
		t.Fatalf("WriteVocabularySetsJSON: %v", err)
	}
	if _, err := preferences.Set(preferences.WriteScope{Env: env, Dir: filepath.Join(root, "project"), DirSet: true}, []string{"mtld=55"}); err != nil {
		t.Fatalf("preferences.Set: %v", err)
	}

	stdout, stderr, unread := finish()
	if stdout != "" || stderr != "" {
		t.Fatalf("library wrote to the process streams: stdout=%q stderr=%q", stdout, stderr)
	}
	if unread != "UNREAD-REQUEST" {
		t.Fatalf("library consumed stdin: %q left of %q", unread, "UNREAD-REQUEST")
	}
	if warn.String() != "warning: stop the Python sidecar: close failed\n" {
		t.Fatalf("warning = %q, want it on the caller's writer", warn.String())
	}
}

// A real child process writes to its own stdout and stderr and reads its own
// stdin. None of that may reach the parent's streams.
func TestSidecarChildStreamsAreIsolatedFromTheProcess(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake interpreter is a shell script")
	}
	root, env := fixture(t)
	python := filepath.Join(root, "fake-python")
	script := "#!/bin/sh\necho CHILD-STDOUT\necho CHILD-STDERR >&2\ncat >/dev/null &\nexit 1\n"
	if err := os.WriteFile(python, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	env = env.With("SESAME_SIDECAR_PYTHON", python).
		With("SESAME_SIDECAR_NO_DAEMON", "1").
		With("XDG_CACHE_HOME", filepath.Join(root, "cache"))
	doc := filepath.Join(root, "project", "doc.md")
	source, _ := os.ReadFile(doc)
	finish := processStreams(t, "UNREAD-REQUEST")

	result, err := measure.Measure(context.Background(), measure.Options{Env: env}, measure.Input{Path: doc, Source: source})
	if err != nil {
		t.Fatalf("Measure: %v", err)
	}

	stdout, stderr, unread := finish()
	if stdout != "" || stderr != "" || unread != "UNREAD-REQUEST" {
		t.Fatalf("child leaked to the process streams: stdout=%q stderr=%q stdin left=%q", stdout, stderr, unread)
	}
	if got := result.Report.MeanTUnitLength; got.Available || got.Reason == "" {
		t.Fatalf("MeanTUnitLength = %+v, want unavailable with the failed start reported", got)
	}
}
