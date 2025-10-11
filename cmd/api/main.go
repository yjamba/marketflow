package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"marketflow/config"
	"marketflow/internal/app/port/output"
	"marketflow/internal/app/usecase"
	"marketflow/internal/core/model"
	httpAdapter "marketflow/internal/infrastructure/adapter/input/http"
	"marketflow/internal/infrastructure/adapter/output/exchange"
	"marketflow/internal/infrastructure/adapter/output/postgres"
	"marketflow/internal/infrastructure/adapter/output/redis"

	_ "github.com/jackc/pgx/v5/stdlib"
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
	db          *sql.DB
	repository  *postgres.MarketDataRepository
	cache       *redis.MarketDataCache
	ctx         context.Context
	cancel      context.CancelFunc
}

func initializeApp(ctx context.Context, cfg *config.Config) (*App, error) {
	slog.Info("Initializing application components...")

	// 1. Initialize PostgreSQL connection
	slog.Info("Connecting to PostgreSQL...")
	dbHost := os.Getenv("DATABASE_HOST")
	if dbHost == "" {
		dbHost = cfg.Database.Host
	}
	dbPort := cfg.Database.Port
	if envPort := os.Getenv("DATABASE_PORT"); envPort != "" {
		fmt.Sscanf(envPort, "%d", &dbPort)
	}

	db, err := postgres.NewPostgresConnection(
		dbHost,
		dbPort,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Database,
		cfg.Database.SSLMode,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}
	slog.Info("PostgreSQL connected successfully")

	// 2. Initialize Redis connection
	slog.Info("Connecting to Redis...")
	redisHost := os.Getenv("REDIS_HOST")
	if redisHost == "" {
		redisHost = cfg.Redis.Host
	}
	redisPort := cfg.Redis.Port
	if envPort := os.Getenv("REDIS_PORT"); envPort != "" {
		fmt.Sscanf(envPort, "%d", &redisPort)
	}

	// Use optional Redis client - allows app to start even if Redis is down
	redisClient := redis.NewRedisClientOptional(
		redisHost,
		redisPort,
		cfg.Redis.Password,
		cfg.Redis.DB,
	)

	// Try to ping Redis but don't fail if unavailable
	pingCtx, pingCancel := context.WithTimeout(ctx, 2*time.Second)
	defer pingCancel()
	if err := redisClient.Ping(pingCtx).Err(); err != nil {
		slog.Warn("Redis is unavailable, will fallback to PostgreSQL", "error", err)
	} else {
		slog.Info("Redis connected successfully")
	}

	// 3. Create output adapters
	storageAdapter := postgres.NewMarketDataRepository(db)
	cacheAdapter := redis.NewMarketDataCache(redisClient)

	// 4. Initialize exchange connections
	updates := make(chan *model.PriceUpdate, 100)

	exchange1Host := os.Getenv("EXCHANGE1_HOST")
	if exchange1Host == "" {
		exchange1Host = "exchange1"
	}
	exchange2Host := os.Getenv("EXCHANGE2_HOST")
	if exchange2Host == "" {
		exchange2Host = "exchange2"
	}
	exchange3Host := os.Getenv("EXCHANGE3_HOST")
	if exchange3Host == "" {
		exchange3Host = "exchange3"
	}

	ex1 := exchange.NewExchangeSource("exchange1", exchange1Host, 40101, updates)
	ex2 := exchange.NewExchangeSource("exchange2", exchange2Host, 40102, updates)
	ex3 := exchange.NewExchangeSource("exchange3", exchange3Host, 40103, updates)

	exchanges := []*exchange.ExchangeSource{ex1, ex2, ex3}

	// Try to connect to exchanges (non-blocking)
	for _, ex := range exchanges {
		if err := ex.Connect(ctx); err != nil {
			slog.Warn("Failed to connect to exchange, will retry later",
				"exchange", ex.Name,
				"error", err)
		} else {
			slog.Info("Connected to exchange", "exchange", ex.Name)
		}
	}

	// 5. Create use case with all dependencies
	// Convert exchange sources to output port interface
	liveDataSources := make([]output.MarketDataSourceOutputPort, len(exchanges))
	for i, ex := range exchanges {
		liveDataSources[i] = ex
	}

	// Extract exchange names and symbols from config
	exchangeNames := make([]string, len(cfg.Exchanges))
	for i, ex := range cfg.Exchanges {
		exchangeNames[i] = ex.Name
	}

	marketDataUseCase := usecase.NewMarketDataUseCase(
		storageAdapter,
		cacheAdapter,
		liveDataSources,
		nil, // testDataSource - will be implemented later
		cfg.App.Symbols,
		exchangeNames,
	)

	// 6. Create HTTP adapter
	httpAdapterInstance := httpAdapter.NewMarketDataHTTPAdapter(marketDataUseCase)
	router := httpAdapterInstance.GetRouter()

	// 7. Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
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
		db:          db,
		repository:  storageAdapter,
		cache:       cacheAdapter,
		ctx:         appCtx,
		cancel:      appCancel,
	}

	// Start consuming price updates in background
	go app.consumePriceUpdates()

	slog.Info("Application initialized successfully",
		"port", cfg.Server.Port,
		"exchanges", len(exchanges),
		"symbols", len(cfg.App.Symbols))

	return app, nil
}

// consumePriceUpdates consumes price updates from exchanges
func (a *App) consumePriceUpdates() {
	updateCount := 0
	for {
		select {
		case update := <-a.updatesChan:
			updateCount++

			// Save to cache (Redis) - fast storage for latest prices
			if err := a.cache.SavePriceUpdate(a.ctx, update); err != nil {
				slog.Warn("Failed to save price update to cache",
					"symbol", update.Symbol,
					"exchange", update.Exchange,
					"error", err)
			}

			// Save to database (PostgreSQL) - persistent storage
			if err := a.repository.SavePriceUpdate(a.ctx, update); err != nil {
				slog.Warn("Failed to save price update to database",
					"symbol", update.Symbol,
					"exchange", update.Exchange,
					"error", err)
			}

			if updateCount%5 == 0 { // Log every 5th update to avoid spam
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

	// Close database connection
	if a.db != nil {
		if err := a.db.Close(); err != nil {
			slog.Warn("Error closing database connection", "error", err)
		} else {
			slog.Info("Database connection closed")
		}
	}

	// Close Redis connection (cache should have a Close method if needed)
	// Note: Redis client from go-redis handles this internally

	// Shutdown HTTP server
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
