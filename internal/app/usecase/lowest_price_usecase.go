package usecase

import (
	"context"
	"marketflow/internal/core/model"
	"time"
)

func (m *MarketDataUseCase) GetLowestPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error) {
	price, err := m.cache.GetPricesForPeriod(ctx, symbol, 5*time.Minute)
	if err != nil {
		return nil, err
	}

	return findLowest(price), nil
}

// GetLowestPriceFromExchange retrieves the lowest price for a symbol from a specific exchange
func (m *MarketDataUseCase) GetLowestPriceFromExchange(ctx context.Context, exchange, symbol string) (*model.PriceUpdate, error) {
	price, err := m.cache.GetPricesFromExchangeForPeriod(ctx, exchange, symbol, 5*time.Minute)
	if err != nil {
		return nil, err
	}

	return findLowest(price), nil
}

// GetLowestPriceForPeriod retrieves the lowest price for a symbol within a specified duration
func (m *MarketDataUseCase) GetLowestPriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.PriceUpdate, error) {
	price, err := m.cache.GetPricesForPeriod(ctx, symbol, duration)
	if err != nil {
		return nil, err
	}
	return findLowest(price), nil
}

// GetLowestPriceFromExchangeForPeriod retrieves the lowest price for a symbol from a specific exchange within a duration
func (m *MarketDataUseCase) GetLowestPriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.PriceUpdate, error) {
	price, err := m.cache.GetPricesFromExchangeForPeriod(ctx, exchange, symbol, duration)
	if err != nil {
		return nil, err
	}

	return findLowest(price), nil
}

func findLowest(prices []*model.PriceUpdate) *model.PriceUpdate {
	if len(prices) == 0 {
		return nil
	}
	lowest := prices[0]
	for _, p := range prices {
		if p.Price < lowest.Price {
			lowest = p
		}
	}
	return lowest

}
