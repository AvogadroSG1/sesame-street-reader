//go:build !unix && !windows

package sidecarsetup

import (
	"context"
	"fmt"
	"os"
)

// startDetached starts the installer with no extra isolation.
func startDetached(_ context.Context, spec Spec, log *os.File) error {
	cmd := command(spec, log)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start the installer: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
