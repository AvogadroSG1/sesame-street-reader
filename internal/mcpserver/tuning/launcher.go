package tuning

import (
	"os/exec"
)

// startDetached starts a system URL opener without a shell. Nil standard streams
// give the child the null device, keeping its output away from MCP stdio.
func startDetached(name, address string, configure func(*exec.Cmd)) error {
	command := exec.Command(name, address)
	if configure != nil {
		configure(command)
	}
	if err := command.Start(); err != nil {
		return err
	}
	go func() {
		_ = command.Wait()
	}()
	return nil
}
