package sidecarsetup_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
)

// A manual installer that claims the root while an automatic launch is under
// way must not have its state overwritten when that launch fails.
func TestALaunchFailureNeverOverwritesALiveManualInstall(t *testing.T) {
	root := t.TempDir()
	launching := make(chan struct{})
	proceed := make(chan struct{})
	launch := func(context.Context, sidecarsetup.Spec) error {
		close(launching)
		<-proceed
		return errors.New("no such executable")
	}
	started := make(chan error, 1)
	go func() {
		_, err := sidecarsetup.TryStart(context.Background(), root, sidecarsetup.Spec{Root: root}, launch)
		started <- err
	}()
	<-launching
	type begun struct {
		run *sidecarsetup.Run
		err error
	}
	manual := make(chan begun, 1)
	go func() {
		run, err := sidecarsetup.BeginWithin(root, 10*time.Second)
		manual <- begun{run, err}
	}()
	// A claim that is not serialized with the launch finishes at once. One that
	// is waits for the launch to end, so give it a short window.
	var early *begun
	select {
	case b := <-manual:
		early = &b
	case <-time.After(300 * time.Millisecond):
	}
	close(proceed)
	if err := <-started; err != nil {
		t.Fatal(err)
	}
	b := func() begun {
		if early != nil {
			return *early
		}
		return <-manual
	}()
	if b.err != nil {
		t.Fatalf("the manual install could not claim the root: %v", b.err)
	}
	defer b.run.Finish(nil)
	snap, err := sidecarsetup.Status(root)
	if err != nil {
		t.Fatal(err)
	}
	if !snap.Live || snap.Outcome != sidecarsetup.OutcomeInstalling {
		t.Fatalf("state = %+v; the live manual installer must stay visible as installing", snap)
	}
}
