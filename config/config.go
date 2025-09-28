package config

import (
	"time"
)

// Config represents the application configuration
type Config struct {
	Server      ServerConfig     `yaml:"server"`
	Database    DatabaseConfig   `yaml:"database"`
	Redis       RedisConfig      `yaml:"redis"`
	Exchanges   []ExchangeConfig `yaml:"exchanges"`
	Generator   GeneratorConfig  `yaml:"generator"`
	App         AppConfig        `yaml:"app"`
	LogLevel    string           `yaml:"logLevel"`
	DefaultMode string           `yaml:"defaultMode"`
}

// ServerConfig represents the server configuration
type ServerConfig struct {
	Port         int           `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"readTimeout"`
	WriteTimeout time.Duration `yaml:"writeTimeout"`
	IdleTimeout  time.Duration `yaml:"idleTimeout"`
}

// DatabaseConfig represents the database configuration
type DatabaseConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	User         string `yaml:"user"`
	Password     string `yaml:"password"`
	Database     string `yaml:"database"`
	SSLMode      string `yaml:"sslMode"`
	MaxOpenConns int    `yaml:"maxOpenConns"`
	MaxIdleConns int    `yaml:"maxIdleConns"`
}

// RedisConfig represents the Redis configuration
type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

// ExchangeConfig represents the exchange configuration
type ExchangeConfig struct {
	Name string `yaml:"name"`
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

// GeneratorConfig represents the generator configuration
type GeneratorConfig struct {
	UpdateInterval time.Duration `yaml:"updateInterval"`
	Volatility     float64       `yaml:"volatility"`
}

// AppConfig represents the application-specific configuration
type AppConfig struct {
	BatchSize          int           `yaml:"batchSize"`
	BatchInterval      time.Duration `yaml:"batchInterval"`
	WorkersPerExchange int           `yaml:"workersPerExchange"`
	CacheExpiration    time.Duration `yaml:"cacheExpiration"`
	DefaultPeriod      time.Duration `yaml:"defaultPeriod"`
	Symbols            []string      `yaml:"symbols"`
}

// LoadConfig loads the configuration from a file
func LoadConfig(path string) (*Config, error) {
	// Implementation omitted per request
	return nil, nil
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	// Implementation omitted per request
	return nil
}
