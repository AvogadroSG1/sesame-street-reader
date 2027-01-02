package tuning

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

func openBrowser(address string) error {
	return startDetached("rundll32.exe", address, func(command *exec.Cmd) {
		command.Args = []string{"rundll32.exe", "url.dll,FileProtocolHandler", address}
		command.SysProcAttr = &syscall.SysProcAttr{
			CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.DETACHED_PROCESS,
		}
	})
}
