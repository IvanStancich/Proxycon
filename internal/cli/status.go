package cli

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/spf13/cobra"
	"proxycon/internal/config"
	"proxycon/internal/token"
)

// statusCmd represents the status command
var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show proxy and auth status",
	Long: `Display the current status of authentication and the proxy server.

Shows whether you are authenticated, when tokens expire, and whether
the proxy server is running.`,
	RunE: runStatus,
}

func init() {
	// No additional flags needed for status command
}

func runStatus(cmd *cobra.Command, args []string) error {
	fmt.Println("Proxycon Status")
	fmt.Println("===============")
	fmt.Println()

	// Authentication status
	printAuthStatus()

	fmt.Println()

	// Proxy server status
	printProxyStatus()

	return nil
}

// printAuthStatus displays the authentication status
func printAuthStatus() {
	fmt.Println("Authentication:")

	storage := token.NewStorage()

	// Check if token exists
	if !storage.TokenExists() {
		fmt.Println("  Status: Not logged in")
		fmt.Println()
		fmt.Println("  Run 'proxycon login' to authenticate.")
		return
	}

	// Try to load the token
	tok, err := storage.LoadToken()
	if err != nil {
		fmt.Println("  Status: Error loading token")
		fmt.Printf("  Error: %v\n", err)
		fmt.Println()
		fmt.Println("  Run 'proxycon login' to re-authenticate.")
		return
	}

	// Check token validity and expiry
	if tok.Expiry.IsZero() {
		// Token has no expiry set
		fmt.Println("  Status: Authenticated")
		fmt.Println("  Token Expires: Unknown (no expiry set)")
	} else {
		now := time.Now()
		if now.After(tok.Expiry) {
			// Token is expired
			fmt.Println("  Status: Expired")
			fmt.Printf("  Token Expired: %s\n", tok.Expiry.Format("2006-01-02 15:04:05"))
			if tok.RefreshToken != "" {
				fmt.Println("  Note: Token will be automatically refreshed on next request.")
			} else {
				fmt.Println()
				fmt.Println("  Run 'proxycon login' to re-authenticate.")
			}
		} else {
			// Token is valid
			fmt.Println("  Status: Authenticated")
			fmt.Printf("  Token Expires: %s (%s remaining)\n",
				tok.Expiry.Format("2006-01-02 15:04:05"),
				formatDuration(tok.Expiry.Sub(now)))

			// Show refresh status
			refresher := token.NewRefresher(storage)
			if refresher.NeedsRefresh(tok) {
				fmt.Println("  Note: Token will be refreshed on next request.")
			}
		}
	}
}

// printProxyStatus displays the proxy server status
func printProxyStatus() {
	fmt.Println("Proxy Server:")

	// Get configuration for address info
	serverCfg := GetConfig()
	host := config.DefaultHost
	port := config.DefaultPort
	if serverCfg != nil {
		host = serverCfg.Server.Host
		port = serverCfg.Server.Port
	}

	// Check if PID file exists and process is running
	pidPath, err := config.PIDFilePath()
	if err != nil {
		fmt.Println("  Status: Unknown")
		fmt.Printf("  Error: %v\n", err)
		return
	}

	data, err := os.ReadFile(pidPath)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("  Status: Stopped")
			return
		}
		fmt.Println("  Status: Unknown")
		fmt.Printf("  Error: %v\n", err)
		return
	}

	pid, err := strconv.Atoi(string(data))
	if err != nil {
		// Invalid PID file
		fmt.Println("  Status: Stopped (invalid PID file)")
		return
	}

	// Check if process is actually running
	process, err := os.FindProcess(pid)
	if err != nil {
		fmt.Println("  Status: Stopped (process not found)")
		return
	}

	if !isProcessRunning(process) {
		fmt.Println("  Status: Stopped (stale PID file)")
		return
	}

	// Process is running
	fmt.Println("  Status: Running")
	fmt.Printf("  Address: http://%s:%d\n", host, port)
	fmt.Printf("  PID: %d\n", pid)
}

// formatDuration formats a duration in a human-readable way
func formatDuration(d time.Duration) string {
	if d < 0 {
		return "expired"
	}

	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60

	if hours > 0 {
		if minutes > 0 {
			return fmt.Sprintf("%dh %dm", hours, minutes)
		}
		return fmt.Sprintf("%dh", hours)
	}

	if minutes > 0 {
		seconds := int(d.Seconds()) % 60
		if seconds > 0 {
			return fmt.Sprintf("%dm %ds", minutes, seconds)
		}
		return fmt.Sprintf("%dm", minutes)
	}

	seconds := int(d.Seconds())
	if seconds > 0 {
		return fmt.Sprintf("%ds", seconds)
	}

	return "less than 1s"
}
