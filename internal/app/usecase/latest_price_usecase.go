package usecase

import (
	"context"

	"marketflow/internal/core/model"
)

func (m *MarketDataUseCase) GetLatestPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error) {
	lastprice, err := m.cache.GetLatestPrice(ctx, symbol)
	if err != nil {
		return nil, err
	}
	return lastprice, nil
}

// GetLatestPriceFromExchange retrieves the latest price for a symbol from a specific exchange
func (m *MarketDataUseCase) GetLatestPriceFromExchange(ctx context.Context, exchange, symbol string) (*model.PriceUpdate, error) {
	// Try cache first (fast, fresh data)
	price, err := m.cache.GetLatestPriceFromExchange(ctx, exchange, symbol)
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
