//go:build !unix

package features

// processAlive has no portable check on this platform. The scenarios that use it
// are tagged @unix and never run here.
func processAlive(int) bool { return false }
