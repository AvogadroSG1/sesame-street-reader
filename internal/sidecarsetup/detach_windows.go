//go:build windows

package sidecarsetup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"

	"golang.org/x/sys/windows"
)

// startDetached starts the installer without a console, in a process group of
// its own, and tries to break it away from the host's Job Object, which may kill
// every process in it when the host exits. The installer is never put in the
// kill-on-close Job Object that the Sidecar's own worker gets. A host whose job
// forbids breakaway leaves the installer in that job: the second attempt starts
// it anyway, and the install can then end with the host. Recovery is the same
// manual repair.
func startDetached(_ context.Context, spec Spec, log *os.File) error {
	const base = windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP
	var startErr error
	for _, flags := range []uint32{base | windows.CREATE_BREAKAWAY_FROM_JOB, base} {
		cmd := command(spec, log)
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags, HideWindow: true}
		if startErr = cmd.Start(); startErr == nil {
			go func() { _ = cmd.Wait() }()
			return nil
		}
		if !errors.Is(startErr, windows.ERROR_ACCESS_DENIED) {
			break
		}
	}
	return fmt.Errorf("start the installer: %w", startErr)
}
