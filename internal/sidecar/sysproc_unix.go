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
	if cmd.Process == nil {
		return nil
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	err := cmd.Process.Kill()
	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	return err
}
