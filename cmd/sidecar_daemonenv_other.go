//go:build !windows

package cmd

// honorSidecarDaemonEnv says whether SESAME_SIDECAR_NO_DAEMON and
// SESAME_SIDECAR_IDLE_TIMEOUT configure the Sidecar daemon on this platform.
const honorSidecarDaemonEnv = true
