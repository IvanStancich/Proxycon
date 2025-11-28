package config

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Logging   LoggingConfig   `yaml:"logging"`
	OAuth     OAuthConfig     `yaml:"oauth"`
	Dashboard DashboardConfig `yaml:"dashboard"`
}

// ServerConfig contains server-related settings
type ServerConfig struct {
	Port int    `yaml:"port"`
	Host string `yaml:"host"`
}

// LoggingConfig contains logging-related settings
type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

// OAuthConfig contains OAuth-related settings
type OAuthConfig struct {
	AutoRefresh      bool    `yaml:"auto_refresh"`
	RefreshThreshold float64 `yaml:"refresh_threshold"`
}

// DashboardConfig contains dashboard-related settings
type DashboardConfig struct {
	Port    int  `yaml:"port"`
	Enabled bool `yaml:"enabled"`
}

// New returns a new Config with default values
func New() *Config {
	return &Config{
		Server: ServerConfig{
			Port: DefaultPort,
			Host: DefaultHost,
		},
		Logging: LoggingConfig{
			Level:  DefaultLogLevel,
			Format: DefaultLogFormat,
		},
		OAuth: OAuthConfig{
			AutoRefresh:      DefaultAutoRefresh,
			RefreshThreshold: TokenRefreshThreshold,
		},
		Dashboard: DashboardConfig{
			Port:    DefaultDashboardPort,
			Enabled: DefaultDashboardEnabled,
		},
	}
}

// Load loads configuration with precedence: defaults < config file < environment variables
func Load() (*Config, error) {
	cfg := New()

	// Load from config file if exists
	if err := cfg.loadFromFile(); err != nil {
		// Only return error if file exists but cannot be read/parsed
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to load config file: %w", err)
		}
	}

	// Apply environment variable overrides
	cfg.applyEnvOverrides()

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// loadFromFile loads configuration from the config file
func (c *Config) loadFromFile() error {
	configPath, err := ConfigFilePath()
	if err != nil {
		return err
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}

	if err := yaml.Unmarshal(data, c); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	return nil
}

// applyEnvOverrides applies environment variable overrides to the configuration
func (c *Config) applyEnvOverrides() {
	// PROXYCON_PORT
	if portStr := os.Getenv("PROXYCON_PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil {
			c.Server.Port = port
		}
	}

	// PROXYCON_HOST
	if host := os.Getenv("PROXYCON_HOST"); host != "" {
		c.Server.Host = host
	}

	// PROXYCON_LOG_LEVEL
	if level := os.Getenv("PROXYCON_LOG_LEVEL"); level != "" {
		c.Logging.Level = level
	}

	// PROXYCON_LOG_FORMAT
	if format := os.Getenv("PROXYCON_LOG_FORMAT"); format != "" {
		c.Logging.Format = format
	}

	// PROXYCON_DASHBOARD_PORT
	if portStr := os.Getenv("PROXYCON_DASHBOARD_PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil {
			c.Dashboard.Port = port
		}
	}

	// PROXYCON_DASHBOARD_ENABLED
	if enabledStr := os.Getenv("PROXYCON_DASHBOARD_ENABLED"); enabledStr != "" {
		if enabled, err := strconv.ParseBool(enabledStr); err == nil {
			c.Dashboard.Enabled = enabled
		}
	}
}

// Validate validates the configuration values
func (c *Config) Validate() error {
	// Validate port range
	if c.Server.Port < 1024 || c.Server.Port > 65535 {
		return fmt.Errorf("port must be between 1024 and 65535, got %d", c.Server.Port)
	}

	// Validate log level
	validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLevels[c.Logging.Level] {
		return fmt.Errorf("invalid log level: %s (must be debug, info, warn, or error)", c.Logging.Level)
	}

	// Validate log format
	validFormats := map[string]bool{"text": true, "json": true}
	if !validFormats[c.Logging.Format] {
		return fmt.Errorf("invalid log format: %s (must be text or json)", c.Logging.Format)
	}

	// Validate refresh threshold
	if c.OAuth.RefreshThreshold < 0.5 || c.OAuth.RefreshThreshold > 0.95 {
		return fmt.Errorf("refresh threshold must be between 0.5 and 0.95, got %f", c.OAuth.RefreshThreshold)
	}

	// Validate dashboard port range
	if c.Dashboard.Port < 1024 || c.Dashboard.Port > 65535 {
		return fmt.Errorf("dashboard port must be between 1024 and 65535, got %d", c.Dashboard.Port)
	}

	// Validate dashboard port is different from server port
	if c.Dashboard.Enabled && c.Dashboard.Port == c.Server.Port {
		return fmt.Errorf("dashboard port (%d) must be different from server port (%d)", c.Dashboard.Port, c.Server.Port)
	}

	return nil
}

// Save saves the configuration to the config file
func (c *Config) Save() error {
	// Ensure config directory exists
	if err := EnsureConfigDir(); err != nil {
		return err
	}

	configPath, err := ConfigFilePath()
	if err != nil {
		return err
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Add header comment
	header := "# Proxycon Configuration\n# Generated automatically - feel free to modify\n\n"
	content := []byte(header + string(data))

	if err := os.WriteFile(configPath, content, FilePermissions); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// EnsureConfigDir creates the config directory if it doesn't exist
func EnsureConfigDir() error {
	dir, err := ConfigDir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, DirPermissions); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	return nil
}

// EnsureTokensDir creates the tokens directory if it doesn't exist
func EnsureTokensDir() error {
	dir, err := TokensDir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, DirPermissions); err != nil {
		return fmt.Errorf("failed to create tokens directory: %w", err)
	}

	return nil
}

// WithPort returns a copy of the config with the specified port
func (c *Config) WithPort(port int) *Config {
	newCfg := *c
	newCfg.Server.Port = port
	return &newCfg
}

// WithHost returns a copy of the config with the specified host
func (c *Config) WithHost(host string) *Config {
	newCfg := *c
	newCfg.Server.Host = host
	return &newCfg
}

// WithLogLevel returns a copy of the config with the specified log level
func (c *Config) WithLogLevel(level string) *Config {
	newCfg := *c
	newCfg.Logging.Level = level
	return &newCfg
}

// Address returns the server address in host:port format
func (c *Config) Address() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

// DashboardAddress returns the dashboard address in host:port format
func (c *Config) DashboardAddress() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Dashboard.Port)
}

// WithDashboardPort returns a copy of the config with the specified dashboard port
func (c *Config) WithDashboardPort(port int) *Config {
	newCfg := *c
	newCfg.Dashboard.Port = port
	return &newCfg
}

// WithDashboardEnabled returns a copy of the config with the specified dashboard enabled state
func (c *Config) WithDashboardEnabled(enabled bool) *Config {
	newCfg := *c
	newCfg.Dashboard.Enabled = enabled
	return &newCfg
}

// parseConfigData parses YAML config data into a Config struct
func parseConfigData(data []byte, c *Config) error {
	return yaml.Unmarshal(data, c)
}

// saveConfigToPath saves config to a specific file path (used for testing)
func saveConfigToPath(c *Config, path string) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Add header comment
	header := "# Proxycon Configuration\n# Generated automatically - feel free to modify\n\n"
	content := []byte(header + string(data))

	if err := os.WriteFile(path, content, FilePermissions); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}
