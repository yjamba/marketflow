package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"marketflow/config"
	"marketflow/internal/core/model"
	"marketflow/internal/infrastructure/adapter/output/exchange"
)

func main() {
	port := flag.Int("port", 0, "Port number")
	help := flag.Bool("help", false, "Show help")
	configPath := flag.String("config", "./config/config.json", "Path to config file")
	flag.Parse()

	if *help {
		printUsage()
		return
	}

	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		slog.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	if *port != 0 {
		cfg.Server.Port = *port
	}

	setupLogging(cfg.LogLevel)

	// Create application context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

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
	var logLevel slog.Level
	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)
}

// App represents main application
type App struct {
	server *http.Server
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
	// Create HTTP handler (placeholder for now - will be connected to real handlers later)
	mux := http.NewServeMux()
	
	// Add a basic health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy","service":"marketflow"}`))
	})
	
	// Add a placeholder API endpoint
	mux.HandleFunc("/api/v1/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"MarketFlow API","version":"1.0"}`))
	})

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      mux,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout),
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout),
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout),
	}

	app := &App{
		server: server,
	}

	slog.Info("Application initialized successfully",
		"port", cfg.Server.Port,
		"readTimeout", cfg.Server.ReadTimeout,
		"writeTimeout", cfg.Server.WriteTimeout)

	return app, nil
}

// Start starts the application
func (a *App) Start() error {
	slog.Info("Starting HTTP server", "address", a.server.Addr)
	
	if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("server error: %w", err)
	}
	
	return nil
}

// Stop stops the application
func (a *App) Stop(ctx context.Context) error {
	slog.Info("Shutting down server gracefully...")
	
	if err := a.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("server shutdown error: %w", err)
	}
	
	slog.Info("Server stopped successfully")
	return nil
}

// setupGracefulShutdown sets up graceful shutdown
func setupGracefulShutdown(ctx context.Context, cancel context.CancelFunc, app *App) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		slog.Info("Received shutdown signal")
		
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()
		
		if err := app.Stop(shutdownCtx); err != nil {
			slog.Error("Error during shutdown", "error", err)
		}
		
		cancel()
	}()
}