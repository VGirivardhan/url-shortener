package config

import (
	"github.com/kelseyhightower/envconfig"
)

// Config holds all configuration for the application
type Config struct {
	Server   ServerConfig   `envconfig:"SERVER"`
	Database DatabaseConfig `envconfig:"DATABASE"`
	Redis    RedisConfig    `envconfig:"REDIS"`
	App      AppConfig      `envconfig:"APP"`
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Port string `envconfig:"PORT" default:"8080"`
	Host string `envconfig:"HOST" default:"localhost"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Host     string `envconfig:"HOST" default:"localhost"`
	Port     string `envconfig:"PORT" default:"5432"`
	Username string `envconfig:"DB_USERNAME" default:"postgres"`
	Password string `envconfig:"PASSWORD" default:"root"`
	Database string `envconfig:"NAME" default:"urlshortener"`
	SSLMode  string `envconfig:"SSL_MODE" default:"disable"`
}

// RedisConfig holds Redis configuration
type RedisConfig struct {
	Host     string `envconfig:"HOST" default:"localhost"`
	Port     string `envconfig:"PORT" default:"6379"`
	Password string `envconfig:"PASSWORD" default:""`
	Database int    `envconfig:"DATABASE" default:"0"`
}

// AppConfig holds application-specific configuration
type AppConfig struct {
	BaseURL           string `envconfig:"BASE_URL" default:"http://localhost:8080"`
	ShortCodeLength   int    `envconfig:"SHORT_CODE_LENGTH" default:"6"`
	DefaultExpiration int    `envconfig:"DEFAULT_EXPIRATION_HOURS" default:"8760"` // 1 year
	CacheTTL          int    `envconfig:"CACHE_TTL_MINUTES" default:"60"`
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	var config Config
	err := envconfig.Process("", &config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}
