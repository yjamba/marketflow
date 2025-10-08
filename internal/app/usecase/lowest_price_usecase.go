package usecase

import (
	"context"
	"marketflow/internal/core/model"
	"time"
)

func (m *MarketDataUseCase) GetLowestPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error) {
	// Implementation omitted per request
	return nil, nil
}

// GetLowestPriceFromExchange retrieves the lowest price for a symbol from a specific exchange
func (m *MarketDataUseCase) GetLowestPriceFromExchange(ctx context.Context, exchange, symbol string) (*model.PriceUpdate, error) {
	// Implementation omitted per request
	return nil, nil
}

// GetLowestPriceForPeriod retrieves the lowest price for a symbol within a specified duration
func (m *MarketDataUseCase) GetLowestPriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.PriceUpdate, error) {
	// Implementation omitted per request
	return nil, nil
}

// GetLowestPriceFromExchangeForPeriod retrieves the lowest price for a symbol from a specific exchange within a duration
func (m *MarketDataUseCase) GetLowestPriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.PriceUpdate, error) {
	// Implementation omitted per request
	return nil, nil
}
