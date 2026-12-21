//go:build unix

package features

import (
	"os/exec"
	"syscall"
)

// hostProcessGroup puts the server in a process group of its own, as a host
// that starts servers does, so a scenario can end the whole group.
func hostProcessGroup(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

// killHostGroup kills the server and every process still in its group.
func killHostGroup(cmd *exec.Cmd) error {
	if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil {
		return cmd.Process.Kill()
	}
	return nil
}
