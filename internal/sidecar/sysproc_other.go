//go:build !unix

package sidecar

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// configureProcess has no process group to set on this platform.
func configureProcess(cmd *exec.Cmd) {}

// killGroup kills the sidecar. Grandchildren are reached only through the
// Windows Job Object, which Client closes.
func killGroup(cmd *exec.Cmd) error {
	return killProcess(cmd)
}

// killGroupMembers has no process group to reach on this platform.
func killGroupMembers(*exec.Cmd) {}

// killProcess kills the sidecar itself. A process that has already gone is not
// an error. On Windows, Wait releases the process handle, after which Kill
// reports EINVAL rather than os.ErrProcessDone.
func killProcess(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	err := cmd.Process.Kill()
	if errors.Is(err, os.ErrProcessDone) || errors.Is(err, syscall.EINVAL) {
		return nil
	}
	return err
}
