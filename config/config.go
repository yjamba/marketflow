package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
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
	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file does not exist: %s", path)
	}

	// Read the file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse YAML
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Validate configuration
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &config, nil
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         8080,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  120 * time.Second,
		},
		Database: DatabaseConfig{
			Host:         "localhost",
			Port:         5432,
			User:         "postgres",
			Password:     "postgres",
			Database:     "marketflow",
			SSLMode:      "disable",
			MaxOpenConns: 25,
			MaxIdleConns: 10,
		},
		Redis: RedisConfig{
			Host:     "localhost",
			Port:     6379,
			Password: "",
			DB:       0,
		},
		Exchanges: []ExchangeConfig{
			{Name: "exchange1", Host: "localhost", Port: 40101},
			{Name: "exchange2", Host: "localhost", Port: 40102},
			{Name: "exchange3", Host: "localhost", Port: 40103},
		},
		Generator: GeneratorConfig{
			UpdateInterval: 500 * time.Millisecond,
			Volatility:     0.005,
		},
		App: AppConfig{
			BatchSize:          100,
			BatchInterval:      5 * time.Second,
			WorkersPerExchange: 5,
			CacheExpiration:    1 * time.Hour,
			DefaultPeriod:      5 * time.Minute,
			Symbols:            []string{"BTCUSDT", "DOGEUSDT", "TONUSDT", "SOLUSDT", "ETHUSDT"},
		},
		LogLevel:    "info",
		DefaultMode: "live",
	}
}

// validateConfig validates the configuration
func validateConfig(config *Config) error {
	if config.Server.Port <= 0 || config.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", config.Server.Port)
	}

	if config.Database.Host == "" {
		return fmt.Errorf("database host cannot be empty")
	}

	if config.Database.Port <= 0 || config.Database.Port > 65535 {
		return fmt.Errorf("invalid database port: %d", config.Database.Port)
	}

	if config.Redis.Host == "" {
		return fmt.Errorf("redis host cannot be empty")
	}

	if config.Redis.Port <= 0 || config.Redis.Port > 65535 {
		return fmt.Errorf("invalid redis port: %d", config.Redis.Port)
	}

	if len(config.App.Symbols) == 0 {
		return fmt.Errorf("at least one symbol must be configured")
	}

	if config.LogLevel == "" {
		config.LogLevel = "info"
	}

	if config.DefaultMode == "" {
		config.DefaultMode = "live"
	}

	return nil
}
