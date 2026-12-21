package mcpserver

import "github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"

// SetFaultHookForTest installs a hook that runs at the start of the
// measurement steps that follow the source checks, and returns the restore.
func SetFaultHookForTest(hook func(hostenv.Env)) (restore func()) {
	previous := faultHook
	faultHook = hook
	return func() { faultHook = previous }
}
