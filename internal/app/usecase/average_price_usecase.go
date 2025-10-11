package usecase

import (
	"context"
	"time"

	"marketflow/internal/core/model"
)

func (m *MarketDataUseCase) GetAveragePrice(ctx context.Context, symbol string) (*model.AggregatedPrice, error) {
	// Try cache first with a short timeout (fast, fresh data)
	cacheCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	prices, err := m.cache.GetPricesForPeriod(cacheCtx, symbol, 5*time.Minute)
	if err != nil {
		// Fallback to database if cache fails
		prices, err = m.storage.GetPricesForPeriod(ctx, symbol, 5*time.Minute)
		if err != nil {
			return nil, err
		}
	}

	// Delegate calculation to domain service
	return m.priceCalculator.CalculateAggregatedPrice(prices, symbol, "")
}

// GetAveragePriceFromExchange retrieves the average price for a symbol from a specific exchange
func (m *MarketDataUseCase) GetAveragePriceFromExchange(ctx context.Context, exchange, symbol string) (*model.AggregatedPrice, error) {
	// Try cache first with a short timeout (fast, fresh data)
	cacheCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	prices, err := m.cache.GetPricesFromExchangeForPeriod(cacheCtx, exchange, symbol, 5*time.Minute)
	if err != nil {
		// Fallback to database if cache fails
		prices, err = m.storage.GetPricesFromExchangeForPeriod(ctx, exchange, symbol, 5*time.Minute)
		if err != nil {
			return nil, err
		}
	}

	// Delegate calculation to domain service
	return m.priceCalculator.CalculateAggregatedPrice(prices, symbol, exchange)
}

// GetAveragePriceForPeriod retrieves the average price for a symbol within a specified duration
func (m *MarketDataUseCase) GetAveragePriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.AggregatedPrice, error) {
	// Try cache first with a short timeout (fast, fresh data)
	cacheCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	prices, err := m.cache.GetPricesForPeriod(cacheCtx, symbol, duration)
	if err != nil {
		// Fallback to database if cache fails
		prices, err = m.storage.GetPricesForPeriod(ctx, symbol, duration)
		if err != nil {
			return nil, err
		}
	}

	// Delegate calculation to domain service
	return m.priceCalculator.CalculateAggregatedPrice(prices, symbol, "")
}

// GetAveragePriceFromExchangeForPeriod retrieves the average price for a symbol from a specific exchange within a duration
func (m *MarketDataUseCase) GetAveragePriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.AggregatedPrice, error) {
	// Try cache first with a short timeout (fast, fresh data)
	cacheCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	prices, err := m.cache.GetPricesFromExchangeForPeriod(cacheCtx, exchange, symbol, duration)
	if err != nil {
		// Fallback to database if cache fails
		prices, err = m.storage.GetPricesFromExchangeForPeriod(ctx, exchange, symbol, duration)
		if err != nil {
			return nil, err
		}
	}

	// Delegate calculation to domain service
	return m.priceCalculator.CalculateAggregatedPrice(prices, symbol, exchange)
}
