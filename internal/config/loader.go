package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	Server  ServerConfig  `yaml:"server"`
	Logging LoggingConfig `yaml:"logging"`
}

// ServerConfig contains server-related configuration
type ServerConfig struct {
	Discovery     DiscoveryConfig     `yaml:"discovery"`
	Devices       []DeviceConfig      `yaml:"devices"`
	Cache         CacheConfig         `yaml:"cache"`
	Subscriptions SubscriptionConfig  `yaml:"subscriptions"`
}

// DiscoveryConfig contains mDNS discovery settings
type DiscoveryConfig struct {
	Enabled        bool   `yaml:"enabled"`
	ServiceName    string `yaml:"service_name"`
	TimeoutSeconds int    `yaml:"timeout_seconds"`
}

// DeviceConfig represents a single IoT device
type DeviceConfig struct {
	Name     string `yaml:"name"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	TLS      bool   `yaml:"tls"`
	Discover bool   `yaml:"discover"`
	Hostname string `yaml:"hostname"`
}

// CacheConfig contains caching settings
type CacheConfig struct {
	DeviceTTLSeconds       int `yaml:"device_ttl_seconds"`
	SensorTTLSeconds       int `yaml:"sensor_ttl_seconds"`
	APIStructureTTLSeconds int `yaml:"api_structure_ttl_seconds"`
}

// SubscriptionConfig contains real-time subscription settings
type SubscriptionConfig struct {
	SensorPollIntervalMS int `yaml:"sensor_poll_interval_ms"`
}

// LoggingConfig contains logging configuration
type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

// Load reads and parses the configuration file
func Load(path string) (*Config, error) {
	// Read file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse YAML
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &cfg, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	// Check that at least one device is configured
	if len(c.Server.Devices) == 0 && !c.Server.Discovery.Enabled {
		return fmt.Errorf("no devices configured and discovery is disabled")
	}

	// Validate device configurations
	for i, device := range c.Server.Devices {
		if device.Name == "" {
			return fmt.Errorf("device %d: name is required", i)
		}

		// If not using discovery, host must be specified
		if !device.Discover && device.Host == "" {
			return fmt.Errorf("device %s: host is required when discovery is disabled", device.Name)
		}

		// If using discovery, hostname should be specified
		if device.Discover && device.Hostname == "" {
			return fmt.Errorf("device %s: hostname is required when using discovery", device.Name)
		}

		// Port defaults
		if device.Port == 0 {
			c.Server.Devices[i].Port = 80
		}
	}

	// Validate log level
	validLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}
	if !validLevels[c.Logging.Level] {
		return fmt.Errorf("invalid log level: %s", c.Logging.Level)
	}

	// Validate log format
	if c.Logging.Format != "json" && c.Logging.Format != "console" {
		return fmt.Errorf("invalid log format: %s (must be 'json' or 'console')", c.Logging.Format)
	}

	return nil
}
