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
	server      *http.Server
	exchanges   []*exchange.ExchangeSource
	updatesChan chan *model.PriceUpdate
	ctx         context.Context
	cancel      context.CancelFunc
}

func initializeApp(ctx context.Context, cfg *config.Config) (*App, error) {
	updates := make(chan *model.PriceUpdate, 100)

	// Get exchange hosts from environment variables or use Docker service names as default
	exchange1Host := os.Getenv("EXCHANGE1_HOST")
	if exchange1Host == "" {
		exchange1Host = "exchange1" // Docker service name
	}
	exchange2Host := os.Getenv("EXCHANGE2_HOST")
	if exchange2Host == "" {
		exchange2Host = "exchange2" // Docker service name
	}
	exchange3Host := os.Getenv("EXCHANGE3_HOST")
	if exchange3Host == "" {
		exchange3Host = "exchange3" // Docker service name
	}

	ex1 := exchange.NewExchangeSource("exchange1", exchange1Host, 40101, updates)
	ex2 := exchange.NewExchangeSource("exchange2", exchange2Host, 40102, updates)
	ex3 := exchange.NewExchangeSource("exchange3", exchange3Host, 40103, updates)

	exchanges := []*exchange.ExchangeSource{ex1, ex2, ex3}

	// Try to connect to exchanges, but don't fail if they're not available
	for _, ex := range exchanges {
		if err := ex.Connect(ctx); err != nil {
			slog.Warn("Failed to connect to exchange, will retry later",
				"exchange", ex.Name,
				"error", err)
		} else {
			slog.Info("Connected to exchange", "exchange", ex.Name)
		}
	}

	// Создаём HTTP mux
	mux := http.NewServeMux()

	// health endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy","service":"marketflow"}`))
	})

	// placeholder API endpoint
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

	// Create app context for managing goroutines
	appCtx, appCancel := context.WithCancel(ctx)

	app := &App{
		server:      server,
		exchanges:   exchanges,
		updatesChan: updates,
		ctx:         appCtx,
		cancel:      appCancel,
	}

	// Start consuming price updates in background
	go app.consumePriceUpdates()

	slog.Info("Application initialized successfully",
		"port", cfg.Server.Port,
		"readTimeout", cfg.Server.ReadTimeout,
		"writeTimeout", cfg.Server.WriteTimeout)

	return app, nil
}

// consumePriceUpdates consumes price updates from exchanges
func (a *App) consumePriceUpdates() {
	updateCount := 0
	for {
		select {
		case update := <-a.updatesChan:
			updateCount++
			// TODO: Process price update (save to cache/database)
			if updateCount%5 == 0 { // Log every 10th update to avoid spam
				slog.Info("Received price updates",
					"count", updateCount,
					"lastSymbol", update.Symbol,
					"lastExchange", update.Exchange,
					"lastPrice", update.Price)
			}
		case <-a.ctx.Done():
			slog.Info("Stopping price update consumer", "totalUpdates", updateCount)
			return
		}
	}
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

	// Cancel app context to stop background goroutines
	a.cancel()

	// Disconnect from exchanges
	for _, ex := range a.exchanges {
		if err := ex.Disconnect(ctx); err != nil {
			slog.Warn("Error disconnecting from exchange",
				"exchange", ex.Name,
				"error", err)
		} else {
			slog.Info("Disconnected from exchange", "exchange", ex.Name)
		}
	}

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
