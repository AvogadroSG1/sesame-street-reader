//go:build windows

package cmd

// honorSidecarDaemonEnv is false on Windows: the Sidecar is stdio-only there,
// so SESAME_SIDECAR_NO_DAEMON and SESAME_SIDECAR_IDLE_TIMEOUT are ignored
// without a warning.
const honorSidecarDaemonEnv = false
