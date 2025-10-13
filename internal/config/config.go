package config

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

//go:embed default.json
var defaultConfigData []byte

//go:embed local.json
var localConfigData []byte

// Config represents the application configuration
type Config struct {
	Server   ServerConfig   `json:"server"`
	Database DatabaseConfig `json:"database"`
	Logging  LoggingConfig  `json:"logging"`
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Port int    `json:"port"`
	Host string `json:"host"`
	Mode string `json:"mode"`
}

// DatabaseConfig holds database-related configuration
type DatabaseConfig struct {
	Name     string `json:"name"`
	User     string `json:"user"`
	Password string `json:"password"`
	Host     string `json:"host"`
	Timeout  int    `json:"timeout"`
}

// LoggingConfig holds logging-related configuration
type LoggingConfig struct {
	Level  string `json:"level"`
	Format string `json:"format"`
}

// Load loads configuration from embedded files or external file
func Load() (*Config, error) {
	if cfg, err := loadFromFile("config.json"); err == nil {
		return cfg, nil
	}

	env := os.Getenv("GO_ENV")
	switch env {
	case "local", "development":
		return loadFromEmbedded(localConfigData)
	default:
		return loadFromEmbedded(defaultConfigData)
	}
}

// loadFromFile loads configuration from an external file
func loadFromFile(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", filename, err)
	}

	return parseConfig(data)
}

// loadFromEmbedded loads configuration from embedded data
func loadFromEmbedded(data []byte) (*Config, error) {
	return parseConfig(data)
}

// parseConfig parses JSON configuration data
func parseConfig(data []byte) (*Config, error) {
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &cfg, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid port: %d", c.Server.Port)
	}

	if c.Server.Host == "" {
		return fmt.Errorf("host cannot be empty")
	}

	if c.Database.Name == "" {
		return fmt.Errorf("database name cannot be empty")
	}

	if c.Database.Host == "" {
		return fmt.Errorf("database host cannot be empty")
	}

	if c.Database.Timeout <= 0 {
		c.Database.Timeout = 10 // default timeout
	}

	return nil
}

// GetAddress returns the server address
func (c *Config) GetAddress() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

// GetMongoURI returns the MongoDB connection URI
func (c *Config) GetMongoURI() string {
	if c.Database.Host == "localhost:27017" {
		return fmt.Sprintf("mongodb://%s:%s@%s/%s",
			c.Database.User, c.Database.Password, c.Database.Host, c.Database.Name)
	}
	return fmt.Sprintf("mongodb+srv://%s:%s@%s",
		c.Database.User, c.Database.Password, c.Database.Host)
}

// GetTimeout returns database timeout duration
func (c *Config) GetTimeout() time.Duration {
	return time.Duration(c.Database.Timeout) * time.Second
}
