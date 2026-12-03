//go:build !unix

package preferences

import "io/fs"

func isGroupOrOtherWritable(fs.FileInfo) bool {
	return false
}
