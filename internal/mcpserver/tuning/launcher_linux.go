package tuning

import (
	"os/exec"
	"syscall"
)

func openBrowser(address string) error {
	return startDetached("xdg-open", address, func(command *exec.Cmd) {
		command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	})
}
