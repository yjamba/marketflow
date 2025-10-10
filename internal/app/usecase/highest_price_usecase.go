package usecase

import (
	"context"
	"marketflow/internal/core/model"
	"time"
)

func (m *MarketDataUseCase) GetHighestPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error) {
	price, err := m.cache.GetPricesForPeriod(ctx, symbol, 5*time.Minute)
	if err != nil {
		return nil, err
	}

	return highestPrice(price), nil

}

// GetHighestPriceFromExchange retrieves the highest price for a symbol from a specific exchange
func (m *MarketDataUseCase) GetHighestPriceFromExchange(ctx context.Context, exchange, symbol string) (*model.PriceUpdate, error) {
	price, err := m.cache.GetPricesFromExchangeForPeriod(ctx, exchange, symbol, 5*time.Minute)
	if err != nil {
		return nil, err
	}

	return highestPrice(price), nil
}

// GetHighestPriceForPeriod retrieves the highest price for a symbol within a specified duration
func (m *MarketDataUseCase) GetHighestPriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.PriceUpdate, error) {
	price, err := m.cache.GetPricesForPeriod(ctx, symbol, duration)
	if err != nil {
		return nil, err
	}

	return highestPrice(price), nil
}

// GetHighestPriceFromExchangeForPeriod retrieves the highest price for a symbol from a specific exchange within a duration
func (m *MarketDataUseCase) GetHighestPriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.PriceUpdate, error) {
	// Implementation omitted per request
	return nil, nil
}

func highestPrice(prices []*model.PriceUpdate) *model.PriceUpdate {
	if len(prices) == 0 {
		return nil
	}
	highest := prices[0]
	for _, p := range prices {
		if p.Price > highest.Price {
			highest = p
		}
	}
	return highest
}
