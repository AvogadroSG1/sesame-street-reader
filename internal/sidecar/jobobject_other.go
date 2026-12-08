//go:build !windows

package sidecar

import (
	"io"
	"os/exec"
)

// attachJob has nothing to do here: on Unix the sidecar runs in its own process
// group, which killGroup reaches. It returns no Job Object and no error.
func attachJob(*exec.Cmd) (io.Closer, error) {
	return nil, nil
}
