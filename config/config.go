package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Duration is a custom type that can unmarshal duration strings
type Duration time.Duration

// UnmarshalJSON implements json.Unmarshaler
func (d *Duration) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	duration, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	*d = Duration(duration)
	return nil
}

// MarshalJSON implements json.Marshaler
func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Duration(d).String())
}

// Config represents the application configuration
type Config struct {
	Server      ServerConfig     `json:"server"`
	Database    DatabaseConfig   `json:"database"`
	Redis       RedisConfig      `json:"redis"`
	Exchanges   []ExchangeConfig `json:"exchanges"`
	Generator   GeneratorConfig  `json:"generator"`
	App         AppConfig        `json:"app"`
	LogLevel    string           `json:"logLevel"`
	DefaultMode string           `json:"defaultMode"`
}

// ServerConfig represents the server configuration
type ServerConfig struct {
	Port         int      `json:"port"`
	ReadTimeout  Duration `json:"readTimeout"`
	WriteTimeout Duration `json:"writeTimeout"`
	IdleTimeout  Duration `json:"idleTimeout"`
}

// DatabaseConfig represents the database configuration
type DatabaseConfig struct {
	Host         string `json:"host"`
	Port         int    `json:"port"`
	User         string `json:"user"`
	Password     string `json:"password"`
	Database     string `json:"database"`
	SSLMode      string `json:"sslMode"`
	MaxOpenConns int    `json:"maxOpenConns"`
	MaxIdleConns int    `json:"maxIdleConns"`
}

// RedisConfig represents the Redis configuration
type RedisConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Password string `json:"password"`
	DB       int    `json:"db"`
}

// ExchangeConfig represents the exchange configuration
type ExchangeConfig struct {
	Name string `json:"name"`
	Host string `json:"host"`
	Port int    `json:"port"`
}

// GeneratorConfig represents the generator configuration
type GeneratorConfig struct {
	UpdateInterval Duration `json:"updateInterval"`
	Volatility     float64  `json:"volatility"`
}

// AppConfig represents the application-specific configuration
type AppConfig struct {
	BatchSize          int      `json:"batchSize"`
	BatchInterval      Duration `json:"batchInterval"`
	WorkersPerExchange int      `json:"workersPerExchange"`
	CacheExpiration    Duration `json:"cacheExpiration"`
	DefaultPeriod      Duration `json:"defaultPeriod"`
	Symbols            []string `json:"symbols"`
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

	// Parse JSON
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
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
			ReadTimeout:  Duration(5 * time.Second),
			WriteTimeout: Duration(10 * time.Second),
			IdleTimeout:  Duration(120 * time.Second),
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
			UpdateInterval: Duration(500 * time.Millisecond),
			Volatility:     0.005,
		},
		App: AppConfig{
			BatchSize:          100,
			BatchInterval:      Duration(5 * time.Second),
			WorkersPerExchange: 5,
			CacheExpiration:    Duration(1 * time.Hour),
			DefaultPeriod:      Duration(5 * time.Minute),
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
