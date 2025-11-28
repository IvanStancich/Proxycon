package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNew(t *testing.T) {
	cfg := New()

	// Verify default values
	if cfg.Server.Port != DefaultPort {
		t.Errorf("expected default port %d, got %d", DefaultPort, cfg.Server.Port)
	}
	if cfg.Server.Host != DefaultHost {
		t.Errorf("expected default host %s, got %s", DefaultHost, cfg.Server.Host)
	}
	if cfg.Logging.Level != DefaultLogLevel {
		t.Errorf("expected default log level %s, got %s", DefaultLogLevel, cfg.Logging.Level)
	}
	if cfg.Logging.Format != DefaultLogFormat {
		t.Errorf("expected default log format %s, got %s", DefaultLogFormat, cfg.Logging.Format)
	}
	if cfg.OAuth.AutoRefresh != DefaultAutoRefresh {
		t.Errorf("expected default auto refresh %v, got %v", DefaultAutoRefresh, cfg.OAuth.AutoRefresh)
	}
	if cfg.OAuth.RefreshThreshold != TokenRefreshThreshold {
		t.Errorf("expected default refresh threshold %f, got %f", TokenRefreshThreshold, cfg.OAuth.RefreshThreshold)
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Config)
		wantErr bool
	}{
		{
			name:    "valid defaults",
			modify:  func(c *Config) {},
			wantErr: false,
		},
		{
			name: "port too low",
			modify: func(c *Config) {
				c.Server.Port = 80
			},
			wantErr: true,
		},
		{
			name: "port too high",
			modify: func(c *Config) {
				c.Server.Port = 70000
			},
			wantErr: true,
		},
		{
			name: "valid port",
			modify: func(c *Config) {
				c.Server.Port = 8080
			},
			wantErr: false,
		},
		{
			name: "invalid log level",
			modify: func(c *Config) {
				c.Logging.Level = "invalid"
			},
			wantErr: true,
		},
		{
			name: "valid log level debug",
			modify: func(c *Config) {
				c.Logging.Level = "debug"
			},
			wantErr: false,
		},
		{
			name: "invalid log format",
			modify: func(c *Config) {
				c.Logging.Format = "xml"
			},
			wantErr: true,
		},
		{
			name: "valid log format json",
			modify: func(c *Config) {
				c.Logging.Format = "json"
			},
			wantErr: false,
		},
		{
			name: "refresh threshold too low",
			modify: func(c *Config) {
				c.OAuth.RefreshThreshold = 0.1
			},
			wantErr: true,
		},
		{
			name: "refresh threshold too high",
			modify: func(c *Config) {
				c.OAuth.RefreshThreshold = 0.99
			},
			wantErr: true,
		},
		{
			name: "valid refresh threshold",
			modify: func(c *Config) {
				c.OAuth.RefreshThreshold = 0.75
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := New()
			tt.modify(cfg)
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfig_ApplyEnvOverrides(t *testing.T) {
	// Save original env vars
	origPort := os.Getenv("PROXYCON_PORT")
	origHost := os.Getenv("PROXYCON_HOST")
	origLevel := os.Getenv("PROXYCON_LOG_LEVEL")
	origFormat := os.Getenv("PROXYCON_LOG_FORMAT")

	// Restore env vars after test
	defer func() {
		os.Setenv("PROXYCON_PORT", origPort)
		os.Setenv("PROXYCON_HOST", origHost)
		os.Setenv("PROXYCON_LOG_LEVEL", origLevel)
		os.Setenv("PROXYCON_LOG_FORMAT", origFormat)
	}()

	// Set test env vars
	os.Setenv("PROXYCON_PORT", "9999")
	os.Setenv("PROXYCON_HOST", "0.0.0.0")
	os.Setenv("PROXYCON_LOG_LEVEL", "debug")
	os.Setenv("PROXYCON_LOG_FORMAT", "json")

	cfg := New()
	cfg.applyEnvOverrides()

	if cfg.Server.Port != 9999 {
		t.Errorf("expected port 9999, got %d", cfg.Server.Port)
	}
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("expected host 0.0.0.0, got %s", cfg.Server.Host)
	}
	if cfg.Logging.Level != "debug" {
		t.Errorf("expected log level debug, got %s", cfg.Logging.Level)
	}
	if cfg.Logging.Format != "json" {
		t.Errorf("expected log format json, got %s", cfg.Logging.Format)
	}
}

func TestConfig_ApplyEnvOverrides_InvalidPort(t *testing.T) {
	// Save original env var
	origPort := os.Getenv("PROXYCON_PORT")
	defer os.Setenv("PROXYCON_PORT", origPort)

	// Set invalid port (should be ignored)
	os.Setenv("PROXYCON_PORT", "not-a-number")

	cfg := New()
	cfg.applyEnvOverrides()

	// Port should remain default
	if cfg.Server.Port != DefaultPort {
		t.Errorf("expected default port %d when env is invalid, got %d", DefaultPort, cfg.Server.Port)
	}
}

func TestConfig_LoadFromFile(t *testing.T) {
	// Create temp directory for test
	tmpDir, err := os.MkdirTemp("", "proxycon-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create config file
	configContent := `server:
  port: 9000
  host: "127.0.0.1"
logging:
  level: "debug"
  format: "json"
oauth:
  auto_refresh: false
  refresh_threshold: 0.75
`
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, []byte(configContent), 0600); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	// Read config
	cfg := New()
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}

	if err := cfg.loadFromData(data); err != nil {
		t.Fatalf("failed to load config from data: %v", err)
	}

	// Verify values
	if cfg.Server.Port != 9000 {
		t.Errorf("expected port 9000, got %d", cfg.Server.Port)
	}
	if cfg.Logging.Level != "debug" {
		t.Errorf("expected log level debug, got %s", cfg.Logging.Level)
	}
	if cfg.Logging.Format != "json" {
		t.Errorf("expected log format json, got %s", cfg.Logging.Format)
	}
	if cfg.OAuth.AutoRefresh != false {
		t.Errorf("expected auto_refresh false, got %v", cfg.OAuth.AutoRefresh)
	}
	if cfg.OAuth.RefreshThreshold != 0.75 {
		t.Errorf("expected refresh_threshold 0.75, got %f", cfg.OAuth.RefreshThreshold)
	}
}

// loadFromData is a helper for testing that loads config from raw data
func (c *Config) loadFromData(data []byte) error {
	return parseConfigData(data, c)
}

func TestConfig_Save(t *testing.T) {
	// Create temp directory for test
	tmpDir, err := os.MkdirTemp("", "proxycon-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	configPath := filepath.Join(tmpDir, "config.yaml")

	cfg := New()
	cfg.Server.Port = 8888
	cfg.Logging.Level = "warn"

	// Save to specific path (test helper)
	if err := cfg.saveToPath(configPath); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	// Verify file exists and has correct permissions
	info, err := os.Stat(configPath)
	if err != nil {
		t.Fatalf("config file not found: %v", err)
	}
	if info.Mode().Perm() != FilePermissions {
		t.Errorf("expected permissions %o, got %o", FilePermissions, info.Mode().Perm())
	}

	// Load and verify content
	loadedCfg := New()
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}
	if err := loadedCfg.loadFromData(data); err != nil {
		t.Fatalf("failed to load config from data: %v", err)
	}

	if loadedCfg.Server.Port != 8888 {
		t.Errorf("expected port 8888 after reload, got %d", loadedCfg.Server.Port)
	}
	if loadedCfg.Logging.Level != "warn" {
		t.Errorf("expected log level warn after reload, got %s", loadedCfg.Logging.Level)
	}
}

// saveToPath is a helper for testing that saves config to a specific path
func (c *Config) saveToPath(path string) error {
	return saveConfigToPath(c, path)
}

func TestConfig_Address(t *testing.T) {
	cfg := New()
	expected := "127.0.0.1:8317"
	if cfg.Address() != expected {
		t.Errorf("expected address %s, got %s", expected, cfg.Address())
	}

	cfg.Server.Port = 9000
	cfg.Server.Host = "0.0.0.0"
	expected = "0.0.0.0:9000"
	if cfg.Address() != expected {
		t.Errorf("expected address %s, got %s", expected, cfg.Address())
	}
}

func TestConfig_WithPort(t *testing.T) {
	cfg := New()
	newCfg := cfg.WithPort(9999)

	// Original should be unchanged
	if cfg.Server.Port != DefaultPort {
		t.Errorf("original config modified, expected %d, got %d", DefaultPort, cfg.Server.Port)
	}

	// New config should have new port
	if newCfg.Server.Port != 9999 {
		t.Errorf("expected new port 9999, got %d", newCfg.Server.Port)
	}
}

func TestConfig_WithHost(t *testing.T) {
	cfg := New()
	newCfg := cfg.WithHost("0.0.0.0")

	// Original should be unchanged
	if cfg.Server.Host != DefaultHost {
		t.Errorf("original config modified, expected %s, got %s", DefaultHost, cfg.Server.Host)
	}

	// New config should have new host
	if newCfg.Server.Host != "0.0.0.0" {
		t.Errorf("expected new host 0.0.0.0, got %s", newCfg.Server.Host)
	}
}

func TestConfig_WithLogLevel(t *testing.T) {
	cfg := New()
	newCfg := cfg.WithLogLevel("debug")

	// Original should be unchanged
	if cfg.Logging.Level != DefaultLogLevel {
		t.Errorf("original config modified, expected %s, got %s", DefaultLogLevel, cfg.Logging.Level)
	}

	// New config should have new level
	if newCfg.Logging.Level != "debug" {
		t.Errorf("expected new log level debug, got %s", newCfg.Logging.Level)
	}
}

func TestConfigDir(t *testing.T) {
	dir, err := ConfigDir()
	if err != nil {
		t.Fatalf("ConfigDir() error: %v", err)
	}

	home, _ := os.UserHomeDir()
	expected := filepath.Join(home, ConfigDirName)
	if dir != expected {
		t.Errorf("expected %s, got %s", expected, dir)
	}
}

func TestConfigFilePath(t *testing.T) {
	path, err := ConfigFilePath()
	if err != nil {
		t.Fatalf("ConfigFilePath() error: %v", err)
	}

	home, _ := os.UserHomeDir()
	expected := filepath.Join(home, ConfigDirName, ConfigFileName)
	if path != expected {
		t.Errorf("expected %s, got %s", expected, path)
	}
}

func TestTokenFilePath(t *testing.T) {
	path, err := TokenFilePath()
	if err != nil {
		t.Fatalf("TokenFilePath() error: %v", err)
	}

	home, _ := os.UserHomeDir()
	expected := filepath.Join(home, ConfigDirName, TokensDirName, TokenFileName)
	if path != expected {
		t.Errorf("expected %s, got %s", expected, path)
	}
}

func TestPIDFilePath(t *testing.T) {
	path, err := PIDFilePath()
	if err != nil {
		t.Fatalf("PIDFilePath() error: %v", err)
	}

	home, _ := os.UserHomeDir()
	expected := filepath.Join(home, ConfigDirName, PIDFileName)
	if path != expected {
		t.Errorf("expected %s, got %s", expected, path)
	}
}

func TestOAuthRedirectURL(t *testing.T) {
	url := OAuthRedirectURL()
	expected := "http://localhost:54545/oauth/callback"
	if url != expected {
		t.Errorf("expected %s, got %s", expected, url)
	}
}
