//go:build unix && !aix && !solaris

package features

import "os"

func isolateBDDDaemon() (func(), error) {
	// Use a short socket path and a short idle timeout so scenarios can reuse
	// the daemon without sharing a user's daemon or leaving one running for 10m.
	runtimeDir, err := os.MkdirTemp("/tmp", "ssr-bdd-*")
	if err != nil {
		return nil, err
	}
	cleanup := func() { _ = os.RemoveAll(runtimeDir) }
	if err := os.Setenv("XDG_RUNTIME_DIR", runtimeDir); err != nil {
		cleanup()
		return nil, err
	}
	if err := os.Setenv("SESAME_SIDECAR_IDLE_TIMEOUT", "5s"); err != nil {
		cleanup()
		return nil, err
	}
	return cleanup, nil
}
