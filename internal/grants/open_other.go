//go:build !unix

package grants

import "os"

func readFlags() int { return os.O_RDONLY }
