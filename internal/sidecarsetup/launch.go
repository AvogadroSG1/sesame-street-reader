package sidecarsetup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// LaunchDetached starts `<executable> sidecar install --dir <root>` as a process
// of its own and returns without waiting for it. The installer outlives the
// calling process: it has its own session on Unix and its own process group,
// console and, where the host allows it, Job Object on Windows. Its input is
// empty and its output goes to the log file under the root, never to the
// calling process's streams, which carry JSON-RPC.
func LaunchDetached(ctx context.Context, spec Spec) error {
	if spec.Executable == "" || !filepath.IsAbs(spec.Executable) {
		return errors.New("the running executable has no absolute path")
	}
	if err := os.MkdirAll(spec.Root, 0o755); err != nil {
		return fmt.Errorf("create the sidecar root: %w", err)
	}
	log, err := os.OpenFile(filepath.Join(spec.Root, LogFile), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("open the install log: %w", err)
	}
	defer func() { _ = log.Close() }()
	return startDetached(ctx, spec, log)
}

// command builds the installer command with its streams set.
func command(spec Spec, log *os.File) *exec.Cmd {
	// The context is deliberately not attached: cancelling a request must not stop
	// an approved install.
	cmd := exec.Command(spec.Executable, "sidecar", "install", "--dir", spec.Root)
	cmd.Dir = spec.Root
	cmd.Env = spec.Env
	cmd.Stdin = nil
	cmd.Stdout = log
	cmd.Stderr = log
	return cmd
}
