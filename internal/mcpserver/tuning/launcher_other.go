//go:build !darwin && !linux && !windows

package tuning

import "errors"

func openBrowser(string) error {
	return errors.New("automatic browser launch is unsupported on this platform")
}
