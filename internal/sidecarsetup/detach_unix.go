//go:build unix

package sidecarsetup

import (
	"context"
	"fmt"
	"os"
	"syscall"
)

// startDetached starts the installer in a new session, so a signal sent to the
// host's process group, or the end of the host's terminal session, never
// reaches it.
func startDetached(_ context.Context, spec Spec, log *os.File) error {
	cmd := command(spec, log)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start the installer: %w", err)
	}
	// Reap the installer if this process outlives it, so it never lingers as a
	// zombie. If this process exits first, the installer carries on and init
	// adopts it.
	go func() { _ = cmd.Wait() }()
	return nil
}
