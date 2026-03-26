package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const (
	DefaultBaseURL = "https://api.crt.guru"
	configFile     = ".certguru.yaml"
)

// Config holds the CLI configuration.
type Config struct {
	APIKey  string `yaml:"api_key"`
	BaseURL string `yaml:"base_url"`
	Output  string `yaml:"output"` // "table" or "json"
}

// Path returns the config file path.
func Path() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return configFile
	}
	return filepath.Join(home, configFile)
}

// Load reads the config file. Returns defaults if file doesn't exist.
func Load() *Config {
	cfg := &Config{
		BaseURL: DefaultBaseURL,
		Output:  "table",
	}

	data, err := os.ReadFile(Path())
	if err != nil {
		return cfg
	}
	_ = yaml.Unmarshal(data, cfg)

	// Env overrides
	if v := os.Getenv("CERTGURU_API_KEY"); v != "" {
		cfg.APIKey = v
	}
	if v := os.Getenv("CERTGURU_BASE_URL"); v != "" {
		cfg.BaseURL = v
	}

	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}

	return cfg
}

// Save writes the config to disk.
func (c *Config) Save() error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	return os.WriteFile(Path(), data, 0600)
}

// Clear removes the config file.
func Clear() error {
	return os.Remove(Path())
}
