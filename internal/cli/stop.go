package cli

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/spf13/cobra"
	"proxycon/internal/config"
)

// Exit codes for stop command
const (
	StopExitSuccess    = 0
	StopExitNotRunning = 1
)

// stopCmd represents the stop command
var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the proxy server",
	Long: `Stop a running Proxycon proxy server daemon.

This command sends a graceful shutdown signal to the running daemon,
allowing it to complete in-flight requests before stopping.`,
	RunE: runStop,
}

func init() {
	// No additional flags needed for stop command
}

func runStop(cmd *cobra.Command, args []string) error {
	pidPath, err := config.PIDFilePath()
	if err != nil {
		return fmt.Errorf("failed to get PID file path: %w", err)
	}

	// Read PID from file
	data, err := os.ReadFile(pidPath)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintln(os.Stderr, "Proxy server is not running")
			os.Exit(StopExitNotRunning)
		}
		return fmt.Errorf("failed to read PID file: %w", err)
	}

	pid, err := strconv.Atoi(string(data))
	if err != nil {
		// Invalid PID file, clean it up
		_ = os.Remove(pidPath)
		fmt.Fprintln(os.Stderr, "Proxy server is not running (invalid PID file removed)")
		os.Exit(StopExitNotRunning)
	}

	// Find the process
	process, err := os.FindProcess(pid)
	if err != nil {
		_ = os.Remove(pidPath)
		fmt.Fprintln(os.Stderr, "Proxy server is not running")
		os.Exit(StopExitNotRunning)
	}

	// Check if process is actually running
	if !isProcessRunning(process) {
		_ = os.Remove(pidPath)
		fmt.Fprintln(os.Stderr, "Proxy server is not running (stale PID file removed)")
		os.Exit(StopExitNotRunning)
	}

	fmt.Printf("Stopping proxy server (PID: %d)...\n", pid)

	// Send termination signal for graceful shutdown
	if err := sendTermSignal(process); err != nil {
		return fmt.Errorf("failed to send shutdown signal: %w", err)
	}

	// Wait for process to exit (up to 5 seconds)
	stopped := waitForProcessExit(process, 5*time.Second)

	if !stopped {
		fmt.Println("Process did not stop gracefully, forcing termination...")
		if err := sendKillSignal(process); err != nil {
			return fmt.Errorf("failed to force kill process: %w", err)
		}
		// Wait a bit more for kill to take effect
		waitForProcessExit(process, 2*time.Second)
	}

	// Remove PID file
	if err := os.Remove(pidPath); err != nil && !os.IsNotExist(err) {
		// Not a critical error, just log it
		if verbose {
			fmt.Fprintf(os.Stderr, "Warning: Failed to remove PID file: %v\n", err)
		}
	}

	fmt.Println("Proxy server stopped")
	return nil
}

// waitForProcessExit waits for a process to exit within the given timeout
// Returns true if the process exited, false if timeout was reached
func waitForProcessExit(process *os.Process, timeout time.Duration) bool {
	done := make(chan bool, 1)

	go func() {
		// Poll every 100ms to check if process is still running
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		for range ticker.C {
			// Check if process is still running
			if !isProcessRunning(process) {
				done <- true
				return
			}
		}
	}()

	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}
