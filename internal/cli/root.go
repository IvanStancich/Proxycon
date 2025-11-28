// Package cli implements the command-line interface for Proxycon.
package cli

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/spf13/cobra"
	"proxycon/internal/config"
)

var (
	// Version information
	appVersion = "dev"
	appCommit  = "none"
	appDate    = "unknown"

	// Global flags
	verbose    bool
	configFile string

	// Shared state
	cfg    *config.Config
	logger *slog.Logger
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "proxycon",
	Short: "A local proxy for Anthropic Max subscription",
	Long: `Proxycon is a lightweight local proxy server that enables Factory Droid CLI
users to leverage their Anthropic Max subscription via OAuth authentication.

It intercepts API key-based requests and converts them to OAuth-authenticated
requests, allowing you to use your Max subscription instead of pay-per-token API access.

Usage:
  proxycon login    - Authenticate with your Anthropic Max account
  proxycon start    - Start the proxy server
  proxycon stop     - Stop a running proxy server daemon
  proxycon status   - Show authentication and proxy status`,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Skip config loading for help and version commands
		if cmd.Name() == "help" || cmd.Name() == "version" {
			return nil
		}

		// Initialize logger based on verbose flag
		initLogger()

		// Load configuration
		var err error
		cfg, err = loadConfig()
		if err != nil {
			return fmt.Errorf("failed to load configuration: %w", err)
		}

		// Override log level if verbose
		if verbose {
			cfg = cfg.WithLogLevel("debug")
			initLogger() // Reinitialize with debug level
		}

		return nil
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() error {
	return rootCmd.Execute()
}

// SetVersion sets the version information for the CLI
func SetVersion(version, commit, date string) {
	appVersion = version
	appCommit = commit
	appDate = date
	rootCmd.Version = fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date)
}

// GetConfig returns the loaded configuration
func GetConfig() *config.Config {
	return cfg
}

// GetLogger returns the initialized logger
func GetLogger() *slog.Logger {
	return logger
}

// IsVerbose returns whether verbose mode is enabled
func IsVerbose() bool {
	return verbose
}

func init() {
	// Global persistent flags
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose/debug logging")
	rootCmd.PersistentFlags().StringVar(&configFile, "config", "", "Config file path (default: ~/.proxycon/config.yaml)")

	// Add subcommands
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(statusCmd)
}

// initLogger initializes the slog logger based on flags and config
func initLogger() {
	level := slog.LevelInfo
	if verbose {
		level = slog.LevelDebug
	} else if cfg != nil {
		switch cfg.Logging.Level {
		case "debug":
			level = slog.LevelDebug
		case "warn":
			level = slog.LevelWarn
		case "error":
			level = slog.LevelError
		default:
			level = slog.LevelInfo
		}
	}

	opts := &slog.HandlerOptions{
		Level: level,
	}

	// Use JSON format if configured
	var handler slog.Handler
	if cfg != nil && cfg.Logging.Format == "json" {
		handler = slog.NewJSONHandler(os.Stderr, opts)
	} else {
		handler = slog.NewTextHandler(os.Stderr, opts)
	}

	logger = slog.New(handler)
	slog.SetDefault(logger)
}

// loadConfig loads configuration from file or defaults
func loadConfig() (*config.Config, error) {
	// If custom config file specified, use it
	if configFile != "" {
		// For custom config files, we need to check if it exists
		if _, err := os.Stat(configFile); err != nil {
			if os.IsNotExist(err) {
				return nil, fmt.Errorf("config file not found: %s", configFile)
			}
			return nil, fmt.Errorf("cannot access config file: %w", err)
		}
		// TODO: Load from custom path when config package supports it
		// For now, fall through to default loading
	}

	// Load using default config loader
	return config.Load()
}
