package config

import (
	"fmt"
	"os"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server ServerConfig  `yaml:"server"`
	Redis  RedisConfig   `yaml:"redis"`
	Routes []RouteConfig `yaml:"routes"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

type RedisConfig struct {
	Address string `yaml:"address"`
}

type RouteConfig struct {
	Path            string          `yaml:"path"`
	BackendURL      string          `yaml:"backend_url"`
	IdentitySource  string          `yaml:"identity_source"` // "ip", "header", "jwt"
	IdentityHeader  string          `yaml:"identity_header"` // Used if source is "header"
	RateLimit       RateLimitConfig `yaml:"rate_limit"`
}

type RateLimitConfig struct {
	Enabled       bool   `yaml:"enabled"`
	Algorithm     string `yaml:"algorithm"`
	Capacity      int64  `yaml:"capacity"`
	Rate          float64 `yaml:"rate"`
	WindowSeconds int64  `yaml:"window_seconds"`
	FailOpen      bool    `yaml:"fail_open"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if envAddr := os.Getenv("REDIS_ADDR"); envAddr != "" {
		cfg.Redis.Address = envAddr
	}

	return &cfg, nil
}
