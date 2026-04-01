package config

import (
	"os"
	"regexp"
	"time"

	"gopkg.in/yaml.v3"

	"poc-multi-conn-db/src/api/infrastructure/database"
)

// Config holds all application configuration
type Config struct {
	App      AppConfig          `yaml:"app"`
	Database database.ConfigMap `yaml:"database"`
}

// AppConfig holds application server settings
type AppConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

// envVarPattern matches ${VAR:-default} or ${VAR} patterns
var envVarPattern = regexp.MustCompile(`\$\{([^}:]+)(?::-([^}]*))?\}`)

// expandEnvVars replaces ${VAR:-default} patterns with environment variable values
func expandEnvVars(data []byte) []byte {
	result := envVarPattern.ReplaceAllFunc(data, func(match []byte) []byte {
		matches := envVarPattern.FindSubmatch(match)
		if len(matches) < 2 {
			return match
		}

		envVar := string(matches[1])
		defaultValue := ""
		if len(matches) >= 3 {
			defaultValue = string(matches[2])
		}

		if value := os.Getenv(envVar); value != "" {
			return []byte(value)
		}
		return []byte(defaultValue)
	})
	return result
}

// Load reads configuration from the specified YAML file
// Supports environment variable expansion: ${VAR:-default}
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Expand environment variables
	data = expandEnvVars(data)

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Set defaults
	if cfg.App.Host == "" {
		cfg.App.Host = "0.0.0.0"
	}
	if cfg.App.Port == 0 {
		cfg.App.Port = 8080
	}

	for name, db := range cfg.Database {
		if db.MaxOpenConns == 0 {
			db.MaxOpenConns = 25
		}
		if db.MaxIdleConns == 0 {
			db.MaxIdleConns = 5
		}
		if db.ConnMaxLifetime == 0 {
			db.ConnMaxLifetime = 5 * time.Minute
		}
		cfg.Database[name] = db
		_ = name // silence unused variable warning
	}

	return &cfg, nil
}
