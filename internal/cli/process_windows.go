//go:build windows

package cli

import (
	"os"
)

// isProcessRunning checks if a process with the given PID is running
func isProcessRunning(process *os.Process) bool {
	// On Windows, FindProcess always succeeds if the PID is valid
	// We need to try to signal the process
	err := process.Signal(os.Interrupt)
	// If the signal fails with "process already finished", it's not running
	// Otherwise, we assume it's running
	return err == nil
}

// sendTermSignal sends a termination signal to a process
func sendTermSignal(process *os.Process) error {
	// On Windows, we use Interrupt signal (similar to SIGTERM)
	return process.Signal(os.Interrupt)
}

// sendKillSignal sends a kill signal to a process
func sendKillSignal(process *os.Process) error {
	return process.Kill()
}
