package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"marketflow/config"
	"marketflow/internal/core/model"
	"marketflow/internal/infrastructure/adapter/output/exchange"
)

func main() {
	// Parse command-line flags
	port := flag.Int("port", 0, "Port number")
	help := flag.Bool("help", false, "Show help")
	configPath := flag.String("config", "./config/config.json", "Path to config file")
	flag.Parse()

	// Show help if requested
	if *help {
		printUsage()
		return
	}

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		slog.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Override port if specified
	if *port != 0 {
		cfg.Server.Port = *port
	}

	// Setup logging
	setupLogging(cfg.LogLevel)

	// Create application context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize dependencies and start the application
	app, err := initializeApp(ctx, cfg)
	if err != nil {
		slog.Error("Failed to initialize application", "error", err)
		os.Exit(1)
	}

	// Set up graceful shutdown
	setupGracefulShutdown(ctx, cancel, app)

	// Start the server
	slog.Info("Starting server", "port", cfg.Server.Port)
	if err := app.Start(); err != nil && err != http.ErrServerClosed {
		slog.Error("Server error", "error", err)
		os.Exit(1)
	}
}

// printUsage prints the usage information
func printUsage() {
	fmt.Println(`Usage:
  marketflow [--port <N>]
  marketflow --help

Options:
  --port N     Port number
  --config     Path to config file
  --help       Show this help message`)
}

// setupLogging configures the logger
func setupLogging(level string) {
	// Implementation omitted per request
}

// App represents the main application
type App struct {
	server *http.Server
	// Other dependencies
}

// initializeApp initializes the application
func initializeApp(ctx context.Context, cfg *config.Config) (*App, error) {
	updates := make(chan *model.PriceUpdate, 100)
	ex1 := exchange.NewExchangeSource("exchange1", "127.0.0.1", 40101, updates)
	ex2 := exchange.NewExchangeSource("exchange2", "127.0.0.1", 40102, updates)
	ex3 := exchange.NewExchangeSource("exchange3", "127.0.0.1", 40103, updates)

	for _, ex := range []*exchange.ExchangeSource{ex1, ex2, ex3} {
		if err := ex.Connect(ctx); err != nil {
			return nil, fmt.Errorf("failed to connect to %s: %w", ex.Name, err)
		}
	}
	srv := &http.Server{
		Addr: fmt.Sprintf(":%d", cfg.Server.Port),
		// Handler: setup your HTTP handlers here
	}
	return &App{server: srv}, nil
}

// Start starts the application
func (a *App) Start() error {
	// Implementation omitted per request
	return nil
}

// Stop stops the application
func (a *App) Stop(ctx context.Context) error {
	// Implementation omitted per request
	return nil
}

// setupGracefulShutdown sets up graceful shutdown
func setupGracefulShutdown(ctx context.Context, cancel context.CancelFunc, app *App) {
	// Implementation omitted per request
}
