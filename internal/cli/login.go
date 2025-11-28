package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"proxycon/internal/config"
	"proxycon/internal/oauth"
)

// loginCmd represents the login command
var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with Anthropic",
	Long: `Authenticate with your Anthropic Max subscription using OAuth.

This command opens your default browser to complete the authentication flow.
After successful authentication, your tokens are securely stored for use by
the proxy server.`,
	RunE: runLogin,
}

func runLogin(cmd *cobra.Command, args []string) error {
	fmt.Println("Opening browser for authentication...")

	// Ensure config directory exists for first-time login
	if err := config.EnsureConfigDir(); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Create authenticator
	authenticator := oauth.NewAuthenticator()

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Perform OAuth login
	if err := authenticator.Login(ctx); err != nil {
		// Provide user-friendly error messages
		if errors.Is(err, oauth.ErrBrowserOpenFailed) {
			return fmt.Errorf("could not open browser. Please open the following URL manually:\n%s", getAuthURL(authenticator))
		}
		if errors.Is(err, oauth.ErrTokenExchangeFailed) {
			return fmt.Errorf("authentication failed: token exchange error. Please try again")
		}
		if errors.Is(err, oauth.ErrStateGeneration) {
			return fmt.Errorf("authentication failed: security error. Please try again")
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("authentication timed out. Please try again and complete the login within 5 minutes")
		}
		return fmt.Errorf("authentication failed: %w", err)
	}

	// Get token file path for the success message
	tokenPath, err := config.TokenFilePath()
	if err != nil {
		tokenPath = "~/.proxycon/tokens/anthropic.json"
	}

	fmt.Printf("Successfully authenticated! Tokens saved to %s\n", tokenPath)
	fmt.Println("\nYou can now start the proxy server with: proxycon start")

	return nil
}

// getAuthURL safely attempts to get the auth URL for manual authentication
func getAuthURL(auth *oauth.Authenticator) string {
	url, _, err := auth.GetAuthURL()
	if err != nil {
		return "(unable to generate authentication URL)"
	}
	return url
}

func init() {
	// No additional flags needed for login command
}
