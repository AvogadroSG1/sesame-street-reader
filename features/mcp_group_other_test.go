//go:build !unix

package features

import "os/exec"

// hostProcessGroup has no process group to set on this platform.
func hostProcessGroup(*exec.Cmd) {}

// killHostGroup kills the server itself.
func killHostGroup(cmd *exec.Cmd) error { return cmd.Process.Kill() }
