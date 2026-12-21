//go:build unix

package grants

import (
	"os"
	"syscall"
)

// readFlags never blocks on a pipe that appears between a check and the open.
func readFlags() int { return os.O_RDONLY | syscall.O_NONBLOCK }
