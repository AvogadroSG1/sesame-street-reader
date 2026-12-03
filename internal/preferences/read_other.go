//go:build !unix

package preferences

import "os"

func preferenceOpenFlags(bool) int {
	return os.O_RDONLY
}
