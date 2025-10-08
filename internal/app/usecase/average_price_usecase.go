package usecase

import (
	"context"
	"marketflow/internal/core/model"
	"time"
)

func (m *MarketDataUseCase) GetAveragePrice(ctx context.Context, symbol string) (*model.AggregatedPrice, error) {
	// Implementation omitted per request
	return nil, nil
}

// GetAveragePriceFromExchange retrieves the average price for a symbol from a specific exchange
func (m *MarketDataUseCase) GetAveragePriceFromExchange(ctx context.Context, exchange, symbol string) (*model.AggregatedPrice, error) {
	// Implementation omitted per request
	return nil, nil
}

// GetAveragePriceForPeriod retrieves the average price for a symbol within a specified duration
func (m *MarketDataUseCase) GetAveragePriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.AggregatedPrice, error) {
	// Implementation omitted per request
	return nil, nil
}

// GetAveragePriceFromExchangeForPeriod retrieves the average price for a symbol from a specific exchange within a duration
func (m *MarketDataUseCase) GetAveragePriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.AggregatedPrice, error) {
	// Implementation omitted per request
	return nil, nil
}
