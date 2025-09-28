package ports

import (
	"context"
	"time"

	"marketflow/internal/domain/model"
)

// PrimaryPort defines the primary port for the application
type PrimaryPort interface {
	// GetLatestPrice retrieves the latest price for a symbol
	GetLatestPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error)

	// GetLatestPriceFromExchange retrieves the latest price for a symbol from a specific exchange
	GetLatestPriceFromExchange(ctx context.Context, exchange, symbol string) (*model.PriceUpdate, error)

	// GetHighestPrice retrieves the highest price for a symbol over the default period
	GetHighestPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error)

	// GetHighestPriceFromExchange retrieves the highest price for a symbol from a specific exchange
	GetHighestPriceFromExchange(ctx context.Context, exchange, symbol string) (*model.PriceUpdate, error)

	// GetHighestPriceForPeriod retrieves the highest price for a symbol within a specified duration
	GetHighestPriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.PriceUpdate, error)

	// GetHighestPriceFromExchangeForPeriod retrieves the highest price for a symbol from a specific exchange within a duration
	GetHighestPriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.PriceUpdate, error)

	// GetLowestPrice retrieves the lowest price for a symbol over the default period
	GetLowestPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error)

	// GetLowestPriceFromExchange retrieves the lowest price for a symbol from a specific exchange
	GetLowestPriceFromExchange(ctx context.Context, exchange, symbol string) (*model.PriceUpdate, error)

	// GetLowestPriceForPeriod retrieves the lowest price for a symbol within a specified duration
	GetLowestPriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.PriceUpdate, error)

	// GetLowestPriceFromExchangeForPeriod retrieves the lowest price for a symbol from a specific exchange within a duration
	GetLowestPriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.PriceUpdate, error)

	// GetAveragePrice retrieves the average price for a symbol over the default period
	GetAveragePrice(ctx context.Context, symbol string) (*model.AggregatedPrice, error)

	// GetAveragePriceFromExchange retrieves the average price for a symbol from a specific exchange
	GetAveragePriceFromExchange(ctx context.Context, exchange, symbol string) (*model.AggregatedPrice, error)

	// GetAveragePriceForPeriod retrieves the average price for a symbol within a specified duration
	GetAveragePriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.AggregatedPrice, error)

	// GetAveragePriceFromExchangeForPeriod retrieves the average price for a symbol from a specific exchange within a duration
	GetAveragePriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.AggregatedPrice, error)

	// GetSystemStatus retrieves the current system status
	GetSystemStatus(ctx context.Context) (*model.SystemStatus, error)

	// SwitchToLiveMode switches the system to live data mode
	SwitchToLiveMode(ctx context.Context) error

	// SwitchToTestMode switches the system to test data mode
	SwitchToTestMode(ctx context.Context) error
}

// StoragePort defines the port for data persistence
type StoragePort interface {
	// SavePriceUpdate saves a price update to the database
	SavePriceUpdate(ctx context.Context, update *model.PriceUpdate) error

	// SaveAggregatedPrice saves an aggregated price record to the database
	SaveAggregatedPrice(ctx context.Context, aggregated *model.AggregatedPrice) error

	// SaveAggregatedPriceBatch saves a batch of aggregated price records to the database
	SaveAggregatedPriceBatch(ctx context.Context, aggregated []*model.AggregatedPrice) error

	// GetLatestPrice retrieves the latest price for a symbol
	GetLatestPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error)

	// GetLatestPriceFromExchange retrieves the latest price for a symbol from a specific exchange
	GetLatestPriceFromExchange(ctx context.Context, exchange, symbol string) (*model.PriceUpdate, error)

	// GetHighestPriceForPeriod retrieves the highest price for a symbol within a specified duration
	GetHighestPriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.PriceUpdate, error)

	// GetHighestPriceFromExchangeForPeriod retrieves the highest price for a symbol from a specific exchange within a duration
	GetHighestPriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.PriceUpdate, error)

	// GetLowestPriceForPeriod retrieves the lowest price for a symbol within a specified duration
	GetLowestPriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.PriceUpdate, error)

	// GetLowestPriceFromExchangeForPeriod retrieves the lowest price for a symbol from a specific exchange within a duration
	GetLowestPriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.PriceUpdate, error)

	// GetAveragePriceForPeriod retrieves the average price for a symbol within a specified duration
	GetAveragePriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.AggregatedPrice, error)

	// GetAveragePriceFromExchangeForPeriod retrieves the average price for a symbol from a specific exchange within a duration
	GetAveragePriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.AggregatedPrice, error)
}

// CachePort defines the port for caching functionality
type CachePort interface {
	// SavePriceUpdate saves a price update to the cache
	SavePriceUpdate(ctx context.Context, update *model.PriceUpdate) error

	// SavePriceUpdateBatch saves a batch of price updates to the cache
	SavePriceUpdateBatch(ctx context.Context, updates []*model.PriceUpdate) error

	// GetLatestPrice retrieves the latest price for a symbol from the cache
	GetLatestPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error)

	// GetLatestPriceFromExchange retrieves the latest price for a symbol from a specific exchange from the cache
	GetLatestPriceFromExchange(ctx context.Context, exchange, symbol string) (*model.PriceUpdate, error)

	// GetPricesForPeriod retrieves all prices for a symbol within a specified duration from the cache
	GetPricesForPeriod(ctx context.Context, symbol string, duration time.Duration) ([]*model.PriceUpdate, error)

	// GetPricesFromExchangeForPeriod retrieves all prices for a symbol from a specific exchange within a duration from the cache
	GetPricesFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) ([]*model.PriceUpdate, error)

	// DeleteExpiredData deletes expired price data from the cache
	DeleteExpiredData(ctx context.Context, olderThan time.Duration) error
}

// MarketDataSourcePort defines the port for fetching market data from external sources
type MarketDataSourcePort interface {
	// Connect establishes a connection to the market data source
	Connect(ctx context.Context) error

	// Disconnect closes the connection to the market data source
	Disconnect(ctx context.Context) error

	// GetStatus returns the connection status of the market data source
	GetStatus(ctx context.Context) (*model.ExchangeStatus, error)

	// Subscribe sets up a channel to receive price updates
	Subscribe(ctx context.Context) (<-chan *model.PriceUpdate, error)
}

// DataGeneratorPort defines the port for generating synthetic market data
type DataGeneratorPort interface {
	// Start starts the data generator
	Start(ctx context.Context) error

	// Stop stops the data generator
	Stop(ctx context.Context) error

	// GetStatus returns the status of the data generator
	GetStatus(ctx context.Context) (*model.ExchangeStatus, error)

	// Subscribe sets up a channel to receive synthetic price updates
	Subscribe(ctx context.Context) (<-chan *model.PriceUpdate, error)
}
