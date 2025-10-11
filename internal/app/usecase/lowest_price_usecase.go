package usecase

import (
	"context"
	"time"

	"marketflow/internal/core/model"
)

func (m *MarketDataUseCase) GetLowestPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error) {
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
	return m.priceCalculator.FindLowestPrice(prices)
}

// GetLowestPriceFromExchange retrieves the lowest price for a symbol from a specific exchange
func (m *MarketDataUseCase) GetLowestPriceFromExchange(ctx context.Context, exchange, symbol string) (*model.PriceUpdate, error) {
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
	return m.priceCalculator.FindLowestPrice(prices)
}

// GetLowestPriceForPeriod retrieves the lowest price for a symbol within a specified duration
func (m *MarketDataUseCase) GetLowestPriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.PriceUpdate, error) {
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
	return m.priceCalculator.FindLowestPrice(prices)
}

// GetLowestPriceFromExchangeForPeriod retrieves the lowest price for a symbol from a specific exchange within a duration
func (m *MarketDataUseCase) GetLowestPriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.PriceUpdate, error) {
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
	return m.priceCalculator.FindLowestPrice(prices)
}
