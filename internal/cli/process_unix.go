//go:build !windows

package cli

import (
	"os"
	"syscall"
)

// isProcessRunning checks if a process with the given PID is running
func isProcessRunning(process *os.Process) bool {
	// On Unix systems, sending signal 0 checks if process exists
	err := process.Signal(syscall.Signal(0))
	return err == nil
}

// sendTermSignal sends SIGTERM to a process
func sendTermSignal(process *os.Process) error {
	return process.Signal(syscall.SIGTERM)
}

// sendKillSignal sends SIGKILL to a process
func sendKillSignal(process *os.Process) error {
	return process.Signal(syscall.SIGKILL)
}
