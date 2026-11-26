//go:build !unix

package sidecar

import (
	"errors"
	"os"
	"os/exec"
)

// configureProcess has no process group to set on this platform.
func configureProcess(cmd *exec.Cmd) {}

// killGroup kills the sidecar. Grandchildren are not reached on this platform.
func killGroup(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	err := cmd.Process.Kill()
	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	return err
}
