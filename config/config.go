package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// Config represents the application configuration
type Config struct {
	App     AppConfig               `json:"app"`
	Plugins map[string]PluginConfig `json:"plugins"`
}

// AppConfig represents application-specific settings
type AppConfig struct {
	Theme      string `json:"theme"`
	LogLevel   string `json:"log_level"`
	AutoUpdate bool   `json:"auto_update"`
}

// PluginConfig represents plugin-specific settings
type PluginConfig struct {
	Enabled bool `json:"enabled"`
}

var defaultConfig = Config{
	App: AppConfig{
		Theme:      "default",
		LogLevel:   "info",
		AutoUpdate: true,
	},
	Plugins: map[string]PluginConfig{
		"dashboard": {Enabled: true},
		"docker":    {Enabled: true},
		"tasks":     {Enabled: true},
		"whoami":    {Enabled: true},
	},
}

// Init initializes the configuration system
func Init() error {
	// Create config directory if it doesn't exist
	configDir, err := getConfigDir()
	if err != nil {
		return fmt.Errorf("failed to get config directory: %w", err)
	}

	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	return nil
}

// LoadConfig loads the configuration from the config file
func LoadConfig() (*Config, error) {
	// For now, return the default config
	// In a real implementation, you would read from a config file
	fmt.Println("Loading configuration... (using default config for now)")
	config := defaultConfig
	return &config, nil
}

// GetConfigInfo returns information about the configuration system
func GetConfigInfo() string {
	configDir, err := getConfigDir()
	if err != nil {
		return fmt.Sprintf("Config system info:\n  Error: %v", err)
	}

	return fmt.Sprintf("Config system info:\n  Config directory: %s\n  Status: Initialized", configDir)
}

// getConfigDir returns the configuration directory path
func getConfigDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, ".config", "cli-tool"), nil
}
