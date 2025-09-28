package input

import (
	"context"
	"time"

	"marketflow/internal/domain/model"
)

// MarketDataUseCaseInputPort defines the input port for market data use cases
type MarketDataUseCaseInputPort interface {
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
