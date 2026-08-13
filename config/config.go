// config/config.go
package config

import (
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

// ServiceConfig represents one backend service route.
// Each service has a URL prefix that maps to a target backend server.
type ServiceConfig struct {
	Name   string `yaml:"name"`
	Prefix string `yaml:"prefix"`
	Target string `yaml:"target"`
}

// RateLimitConfig holds the rate limiting settings.
type RateLimitConfig struct {
	RequestsPerSecond float64 `yaml:"requests_per_second"`
	Burst             int     `yaml:"burst"`
}

// CacheConfig holds the caching settings.
type CacheConfig struct {
	Capacity   int `yaml:"capacity"`
	TTLSeconds int `yaml:"ttl_seconds"`
}

// RedisConfig holds the Redis connection settings.
type RedisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}


// ServerConfig holds the gateway server settings.
type ServerConfig struct {
	Port int `yaml:"port"`
}

// Config is the root configuration struct that maps to config.yaml.
type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Services  []ServiceConfig `yaml:"services"`
	RateLimit RateLimitConfig `yaml:"rate_limit"`
	Cache     CacheConfig     `yaml:"cache"`
	Redis     RedisConfig     `yaml:"redis"`
}

// Load reads the YAML config file from the given path
// and returns a parsed Config struct.
func Load(path string) (*Config, error) {
	// Read the raw bytes from the file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Parse the YAML into our Config struct
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	log.Printf("[CONFIG] Loaded %d service(s) from %s", len(cfg.Services), path)
	return &cfg, nil
}
