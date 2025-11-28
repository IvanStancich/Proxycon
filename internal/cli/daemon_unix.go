//go:build !windows

package cli

import (
	"os/exec"
	"syscall"
)

// setDaemonSysProcAttr sets the system process attributes for daemon mode on Unix
func setDaemonSysProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}
}
