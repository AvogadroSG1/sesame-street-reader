//go:build !windows

package cmd

import "errors"

// readSmartAppControlState reports that Smart App Control does not exist on
// this platform.
func readSmartAppControlState() (uint64, error) {
	return 0, errors.ErrUnsupported
}
