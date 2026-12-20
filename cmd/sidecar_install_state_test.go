package cmd

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
)

// A manual install publishes the same install state an approved background
// install does, so the MCP server notices the repair.
func TestSidecarInstallRecordsItsOutcomeInTheSharedInstallState(t *testing.T) {
	for _, tc := range []struct {
		name        string
		failOn      string
		wantOutcome string
		wantRev     int64
		wantError   string
	}{
		{"success publishes a revision", "", sidecarsetup.OutcomeReady, 1, ""},
		{"a failed uv sync is recorded", "/fake/uv", sidecarsetup.OutcomeFailed, 0, "install the sidecar environment: boom"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv(sidecarModelCacheEnv, "")
			stubSidecarTools(t, true, tc.failOn)
			var stdout, stderr bytes.Buffer
			_ = runSidecarInstall(context.Background(), &stdout, &stderr, root)
			snap, err := sidecarsetup.Status(root)
			if err != nil || snap.Outcome != tc.wantOutcome || snap.Revision != tc.wantRev || snap.Error != tc.wantError || snap.Live {
				t.Fatalf("install state = %+v, err %v; want outcome %q revision %d error %q", snap, err, tc.wantOutcome, tc.wantRev, tc.wantError)
			}
		})
	}
}

func TestSidecarInstallRefusesToRunBesideAnotherInstall(t *testing.T) {
	root := t.TempDir()
	stubSidecarTools(t, true, "")
	other, err := sidecarsetup.Begin(root)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Finish(nil)
	var stdout, stderr bytes.Buffer
	err = runSidecarInstall(context.Background(), &stdout, &stderr, root)
	if err == nil || !strings.Contains(err.Error(), "another sidecar install is already running") {
		t.Fatalf("error = %v, want a refusal naming the running install", err)
	}
}
