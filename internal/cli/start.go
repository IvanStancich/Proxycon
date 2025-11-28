package cli

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"proxycon/internal/config"
	"proxycon/internal/dashboard"
	"proxycon/internal/proxy"
	"proxycon/internal/token"
)

// Exit codes for start command
const (
	ExitCodeSuccess      = 0
	ExitCodeNotLoggedIn  = 1
	ExitCodePortInUse    = 2
	ExitCodeConfigError  = 3
	ExitCodeDaemonExists = 4
)

var (
	startPort       int
	startDaemon     bool
	noDashboard     bool
	dashboardPort   int
)

// startCmd represents the start command
var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the proxy server",
	Long: `Start the Proxycon proxy server.

The proxy server listens on the configured address and forwards API requests
to Anthropic's API with OAuth authentication from your Max subscription.

In foreground mode (default), the server runs in the current terminal and
logs are output to stdout. Use Ctrl+C to stop the server.

In daemon mode (-d), the server runs in the background. Use 'proxycon stop'
to stop a running daemon.`,
	RunE: runStart,
}

func init() {
	startCmd.Flags().IntVarP(&startPort, "port", "p", 0, "Port to listen on (default: from config or 8317)")
	startCmd.Flags().BoolVarP(&startDaemon, "daemon", "d", false, "Run as a background daemon")
	startCmd.Flags().BoolVar(&noDashboard, "no-dashboard", false, "Disable the web dashboard")
	startCmd.Flags().IntVar(&dashboardPort, "dashboard-port", 0, "Port for the dashboard (default: 8318)")
}

func runStart(cmd *cobra.Command, args []string) error {
	// Pre-run checks

	// 1. Verify user is logged in
	storage := token.NewStorage()
	if !storage.TokenExists() {
		fmt.Fprintln(os.Stderr, "Error: Not logged in. Please run 'proxycon login' first.")
		os.Exit(ExitCodeNotLoggedIn)
	}

	// Verify token can be loaded
	tok, err := storage.LoadToken()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to load authentication token: %v\n", err)
		fmt.Fprintln(os.Stderr, "Please run 'proxycon login' to re-authenticate.")
		os.Exit(ExitCodeNotLoggedIn)
	}

	// Check if token is expired
	if !tok.Valid() {
		fmt.Fprintln(os.Stderr, "Warning: Authentication token has expired. Token will be refreshed on first request.")
	}

	// 2. Get configuration
	serverCfg := GetConfig()
	if serverCfg == nil {
		fmt.Fprintln(os.Stderr, "Error: Failed to load configuration.")
		os.Exit(ExitCodeConfigError)
	}

	// Override port if specified via flag
	if startPort > 0 {
		if startPort < 1024 || startPort > 65535 {
			fmt.Fprintf(os.Stderr, "Error: Port must be between 1024 and 65535, got %d\n", startPort)
			os.Exit(ExitCodeConfigError)
		}
		serverCfg = serverCfg.WithPort(startPort)
	}

	// Override dashboard settings if specified via flags
	if noDashboard {
		serverCfg = serverCfg.WithDashboardEnabled(false)
	}
	if dashboardPort > 0 {
		if dashboardPort < 1024 || dashboardPort > 65535 {
			fmt.Fprintf(os.Stderr, "Error: Dashboard port must be between 1024 and 65535, got %d\n", dashboardPort)
			os.Exit(ExitCodeConfigError)
		}
		serverCfg = serverCfg.WithDashboardPort(dashboardPort)
	}

	// Validate that proxy and dashboard ports are different
	if serverCfg.Dashboard.Enabled && serverCfg.Dashboard.Port == serverCfg.Server.Port {
		fmt.Fprintf(os.Stderr, "Error: Dashboard port (%d) must be different from proxy port (%d)\n",
			serverCfg.Dashboard.Port, serverCfg.Server.Port)
		os.Exit(ExitCodeConfigError)
	}

	// 3. Check if port is available
	if !isPortAvailable(serverCfg.Server.Host, serverCfg.Server.Port) {
		fmt.Fprintf(os.Stderr, "Error: Port %d is already in use.\n", serverCfg.Server.Port)
		fmt.Fprintln(os.Stderr, "Either stop the process using this port or use --port to specify a different port.")
		os.Exit(ExitCodePortInUse)
	}

	// 3b. Check if dashboard port is available (if dashboard is enabled)
	if serverCfg.Dashboard.Enabled {
		if !isPortAvailable(serverCfg.Server.Host, serverCfg.Dashboard.Port) {
			fmt.Fprintf(os.Stderr, "Error: Dashboard port %d is already in use.\n", serverCfg.Dashboard.Port)
			fmt.Fprintln(os.Stderr, "Use --dashboard-port to specify a different port or --no-dashboard to disable.")
			os.Exit(ExitCodePortInUse)
		}
	}

	// 4. Check for existing daemon (in daemon mode)
	if startDaemon {
		if isDaemonRunning() {
			fmt.Fprintln(os.Stderr, "Error: A proxy server daemon is already running.")
			fmt.Fprintln(os.Stderr, "Use 'proxycon stop' to stop it first, or 'proxycon status' to check its state.")
			os.Exit(ExitCodeDaemonExists)
		}
	}

	// Start the server
	if startDaemon {
		return startDaemonMode(serverCfg)
	}
	return startForegroundMode(serverCfg, storage)
}

// startForegroundMode starts the server in the foreground
func startForegroundMode(cfg *config.Config, storage *token.Storage) error {
	logger := GetLogger()

	// Create dashboard store and collector
	store := dashboard.NewStore()
	collector := dashboard.NewCollector(store)

	// Create token refresher
	refresher := token.NewRefresher(storage)

	// Create activity recorder that wraps the collector
	// This adapts the collector's methods (which return values) to the recorder's function signature
	recorder := &proxy.ActivityRecorder{
		RecordRequest: func(method, path, model string, streaming bool) {
			collector.RecordRequest(method, path, model, streaming)
		},
		RecordResponse: func(method, path, model string, status int, startTime time.Time, streaming bool) {
			collector.RecordResponse(method, path, model, status, startTime, streaming)
		},
		RecordError: func(method, path, model string, errMsg string, streaming bool) {
			collector.RecordError(method, path, model, errMsg, streaming)
		},
	}

	// Create proxy server with activity recorder
	proxyServer := proxy.NewServer(cfg, refresher,
		proxy.WithServerLogger(logger),
		proxy.WithServerActivityRecorder(recorder),
	)

	// Set up context with signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Set up signal handling
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		select {
		case sig := <-sigCh:
			logger.Info("received shutdown signal", "signal", sig.String())
			cancel()
		case <-ctx.Done():
		}
	}()

	// Print startup messages
	fmt.Printf("Starting proxy server on http://%s:%d\n", cfg.Server.Host, cfg.Server.Port)

	// Start dashboard server if enabled
	var dashboardServer *dashboard.Server
	if cfg.Dashboard.Enabled {
		dashboardCfg := dashboard.DefaultServerConfig()
		dashboardCfg.Port = cfg.Dashboard.Port
		dashboardCfg.Host = cfg.Server.Host

		dashboardServer = dashboard.NewServer(store, collector,
			dashboard.WithLogger(logger),
			dashboard.WithServerConfig(dashboardCfg),
			dashboard.WithAppConfig(cfg),
			dashboard.WithTokenStorage(storage),
			dashboard.WithTokenRefresher(refresher),
		)

		// Start dashboard server in goroutine
		dashErrCh, err := dashboardServer.StartAsync()
		if err != nil {
			return fmt.Errorf("failed to start dashboard server: %w", err)
		}

		// Handle dashboard server errors in goroutine
		go func() {
			if err := <-dashErrCh; err != nil {
				logger.Error("dashboard server error", "error", err)
			}
		}()

		fmt.Printf("Dashboard available at http://%s:%d\n", cfg.Server.Host, cfg.Dashboard.Port)
	}

	fmt.Println("Press Ctrl+C to stop the server.")
	fmt.Println()

	// Start proxy server (blocking)
	if err := proxyServer.Start(ctx); err != nil {
		// Shutdown dashboard server if it was started
		if dashboardServer != nil {
			_ = dashboardServer.Shutdown(context.Background())
		}
		return fmt.Errorf("proxy server error: %w", err)
	}

	// Shutdown dashboard server gracefully
	if dashboardServer != nil {
		if err := dashboardServer.Shutdown(context.Background()); err != nil {
			logger.Error("error shutting down dashboard server", "error", err)
		}
	}

	fmt.Println("\nProxy server stopped.")
	return nil
}

// startDaemonMode starts the server as a background daemon
func startDaemonMode(cfg *config.Config) error {
	// Get the path to the current executable
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}

	// Build command arguments for the child process
	args := []string{"start"}
	if startPort > 0 {
		args = append(args, "--port", strconv.Itoa(startPort))
	}
	if verbose {
		args = append(args, "--verbose")
	}
	if configFile != "" {
		args = append(args, "--config", configFile)
	}
	if noDashboard {
		args = append(args, "--no-dashboard")
	}
	if dashboardPort > 0 {
		args = append(args, "--dashboard-port", strconv.Itoa(dashboardPort))
	}

	// Create the child process
	cmd := exec.Command(executable, args...)

	// Detach from parent (platform-specific)
	setDaemonSysProcAttr(cmd)

	// Redirect output to null or log file
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("failed to open /dev/null: %w", err)
	}
	defer devNull.Close()

	cmd.Stdin = nil
	cmd.Stdout = devNull
	cmd.Stderr = devNull

	// Start the background process
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start daemon: %w", err)
	}

	// Write PID file
	pidPath, err := config.PIDFilePath()
	if err != nil {
		return fmt.Errorf("failed to get PID file path: %w", err)
	}

	if err := os.WriteFile(pidPath, []byte(strconv.Itoa(cmd.Process.Pid)), config.FilePermissions); err != nil {
		// Try to kill the process if we can't write the PID file
		_ = cmd.Process.Kill()
		return fmt.Errorf("failed to write PID file: %w", err)
	}

	fmt.Printf("Proxy server started in background (PID: %d)\n", cmd.Process.Pid)
	fmt.Printf("Listening on http://%s:%d\n", cfg.Server.Host, cfg.Server.Port)
	if cfg.Dashboard.Enabled {
		fmt.Printf("Dashboard available at http://%s:%d\n", cfg.Server.Host, cfg.Dashboard.Port)
	}
	fmt.Println("\nUse 'proxycon stop' to stop the server.")

	return nil
}

// isPortAvailable checks if a port is available for binding
func isPortAvailable(host string, port int) bool {
	addr := fmt.Sprintf("%s:%d", host, port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return false
	}
	listener.Close()
	return true
}

// isDaemonRunning checks if a daemon process is already running
func isDaemonRunning() bool {
	pidPath, err := config.PIDFilePath()
	if err != nil {
		return false
	}

	data, err := os.ReadFile(pidPath)
	if err != nil {
		return false
	}

	pid, err := strconv.Atoi(string(data))
	if err != nil {
		return false
	}

	// Check if process exists
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	// Check if process is actually running
	return isProcessRunning(process)
}
