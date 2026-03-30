// Package config handles the application configuration by loading settings from external sources.
package config

import (
	"fmt"
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the complete application configuration structure.
type Config struct {
	Server Server `yaml:"http_server"`
	Logger Logger `yaml:"logger"`
}

// Server defines the configuration parameters for the HTTP server.
type Server struct {
	Port string `yaml:"port"`
}

// Logger defines the configuration parameters for the application logger.
type Logger struct {
	Level string `yaml:"level"`
}

// Load reads and parses the configuration from a YAML file at the specified file system path.
func Load(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open config file: %w", err)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			log.Printf("warning: failed to close config file: %v", closeErr)
		}
	}()

	var cfg Config
	decoder := yaml.NewDecoder(f)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("cannot decode config file: %w", err)
	}

	return &cfg, nil
}

// Must loads the configuration from the default path and panics if the operation fails.
func Must() *Config {
	cfg, err := Load("config/config.yaml")
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}
	return cfg
}
