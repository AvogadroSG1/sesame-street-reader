//go:build unix

package sidecar

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// configureProcess starts the sidecar in its own process group, so that killGroup
// can reach any grandchild it started.
func configureProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killGroup kills the sidecar's process group, which holds the sidecar and any
// grandchild, then the sidecar itself. A process that has already gone is not an error.
func killGroup(cmd *exec.Cmd) error {
	killGroupMembers(cmd)
	return killProcess(cmd)
}

// killGroupMembers kills every process left in the sidecar's process group. It
// does not touch the sidecar's own process handle, so it is safe after Wait.
func killGroupMembers(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}

// killProcess kills the sidecar itself. A process that has already gone is not an error.
func killProcess(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	err := cmd.Process.Kill()
	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	return err
}
