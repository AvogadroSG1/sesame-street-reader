//go:build unix

package preferences

import (
	"os"
	"syscall"
)

func preferenceOpenFlags(noFollow bool) int {
	flags := os.O_RDONLY | syscall.O_NONBLOCK
	if noFollow {
		flags |= syscall.O_NOFOLLOW
	}
	return flags
}
