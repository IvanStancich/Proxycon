//go:build windows

package cli

import (
	"os/exec"
)

// setDaemonSysProcAttr sets the system process attributes for daemon mode on Windows
// On Windows, we use a different mechanism to detach the process
func setDaemonSysProcAttr(cmd *exec.Cmd) {
	// Windows doesn't support Setsid, but the process will still be detached
	// when started without a console window
}
