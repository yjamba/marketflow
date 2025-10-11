package usecase

import (
	"context"
	"time"

	"marketflow/internal/core/model"
)

func (m *MarketDataUseCase) GetLatestPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error) {
	// Try cache first with a short timeout (fast, fresh data)
	cacheCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	
	lastprice, err := m.cache.GetLatestPrice(cacheCtx, symbol)
	if err == nil {
		return lastprice, nil
	}

	// Fallback to database if cache fails
	lastprice, err = m.storage.GetLatestPrice(ctx, symbol)
	if err != nil {
		return nil, err
	}
	return lastprice, nil
}

// GetLatestPriceFromExchange retrieves the latest price for a symbol from a specific exchange
func (m *MarketDataUseCase) GetLatestPriceFromExchange(ctx context.Context, exchange, symbol string) (*model.PriceUpdate, error) {
	// Try cache first with a short timeout (fast, fresh data)
	cacheCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	
	price, err := m.cache.GetLatestPriceFromExchange(cacheCtx, exchange, symbol)
	if err == nil {
		return price, nil
	}

	// Fallback to database if cache fails
	price, err = m.storage.GetLatestPriceFromExchange(ctx, exchange, symbol)
	if err != nil {
		return nil, err
	}
	return price, nil
}
