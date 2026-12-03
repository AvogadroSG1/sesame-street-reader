//go:build unix

package preferences

import "io/fs"

func isGroupOrOtherWritable(info fs.FileInfo) bool {
	return info.Mode().Perm()&0o022 != 0
}
