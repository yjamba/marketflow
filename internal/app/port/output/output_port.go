package output

import (
	"context"
	"time"

	"marketflow/internal/core/model"
)

// StorageOutputPort defines the output port for data persistence
type StorageOutputPort interface {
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

	// GetPricesForPeriod retrieves all prices for a symbol within a specified duration
	GetPricesForPeriod(ctx context.Context, symbol string, duration time.Duration) ([]*model.PriceUpdate, error)

	// GetPricesFromExchangeForPeriod retrieves all prices for a symbol from a specific exchange within a duration
	GetPricesFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) ([]*model.PriceUpdate, error)
}

// CacheOutputPort defines the output port for caching functionality
type CacheOutputPort interface {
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

// MarketDataSourceOutputPort defines the output port for fetching market data from external sources
type MarketDataSourceOutputPort interface {
	// Connect establishes a connection to the market data source
	Connect(ctx context.Context) error

	// Disconnect closes the connection to the market data source
	Disconnect(ctx context.Context) error

	// GetStatus returns the connection status of the market data source
	GetStatus(ctx context.Context) (*model.ExchangeStatus, error)

	// Subscribe sets up a channel to receive price updates
	Subscribe(ctx context.Context) (<-chan *model.PriceUpdate, error)
}

// DataGeneratorOutputPort defines the output port for generating synthetic market data
type DataGeneratorOutputPort interface {
	// Start starts the data generator
	Start(ctx context.Context) error

	// Stop stops the data generator
	Stop(ctx context.Context) error

	// GetStatus returns the status of the data generator
	GetStatus(ctx context.Context) (*model.ExchangeStatus, error)

	// Subscribe sets up a channel to receive synthetic price updates
	Subscribe(ctx context.Context) (<-chan *model.PriceUpdate, error)
}
