package usecase

import (
	"context"
	"marketflow/internal/core/model"
	"time"
)

func (m *MarketDataUseCase) GetAveragePrice(ctx context.Context, symbol string) (*model.AggregatedPrice, error) {
	price, err := m.cache.GetPricesForPeriod(ctx, symbol, 5*time.Minute)
	if err != nil {
		return nil, err
	}

	if len(price) == 0 {
		return nil, err
	}

	var sum float64
	min := price[0].Price
	max := price[0].Price

	for _, p := range price {
		sum += p.Price
		if p.Price < min {
			min = p.Price
		}
		if p.Price > max {
			max = p.Price
		}
	}
	avg := sum / float64(len(price))

	return &model.AggregatedPrice{
		Symbol:       symbol,
		Exchange:     "",
		Timestamp:    time.Now(),
		AveragePrice: avg,
		MinPrice:     min,
		MaxPrice:     max,
	}, nil

}

// GetAveragePriceFromExchange retrieves the average price for a symbol from a specific exchange
func (m *MarketDataUseCase) GetAveragePriceFromExchange(ctx context.Context, exchange, symbol string) (*model.AggregatedPrice, error) {
	price, err := m.cache.GetPricesFromExchangeForPeriod(ctx, exchange, symbol, 5*time.Minute)
	if err != nil {
		return nil, err
	}

	if len(price) == 0 {
		return nil, err
	}

	var sum float64
	min := price[0].Price
	max := price[0].Price

	for _, p := range price {
		sum += p.Price

		if p.Price < min {
			min = p.Price
		}

		if p.Price > max {
			max = p.Price
		}
	}

	avg := sum / float64(len(price))

	return &model.AggregatedPrice{
		Symbol:       symbol,
		Exchange:     exchange,
		Timestamp:    time.Now(),
		AveragePrice: avg,
		MaxPrice:     max,
		MinPrice:     min,
	}, nil
}

// GetAveragePriceForPeriod retrieves the average price for a symbol within a specified duration
func (m *MarketDataUseCase) GetAveragePriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.AggregatedPrice, error) {
	price, err := m.cache.GetPricesForPeriod(ctx, symbol, duration)
	if err != nil {
		return nil, err
	}

	if len(price) == 0 {
		return nil, err
	}

	var sum float64
	min := price[0].Price
	max := price[0].Price

	for _, p := range price {
		sum += p.Price
		if p.Price < min {
			min = p.Price
		}
		if p.Price > max {
			max = p.Price
		}
	}
	avg := sum / float64(len(price))

	return &model.AggregatedPrice{
		Symbol:       symbol,
		AveragePrice: avg,
		Timestamp:    time.Now(),
		MinPrice:     min,
		MaxPrice:     max,
	}, nil
}

// GetAveragePriceFromExchangeForPeriod retrieves the average price for a symbol from a specific exchange within a duration
func (m *MarketDataUseCase) GetAveragePriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.AggregatedPrice, error) {
	price, err := m.cache.GetPricesFromExchangeForPeriod(ctx, exchange, symbol, duration)

	if err != nil {
		return nil, err
	}

	if len(price) == 0 {
		return nil, err
	}

	var sum float64
	min := price[0].Price
	max := price[0].Price

	for _, p := range price {
		sum += p.Price

		if p.Price < min {
			min = p.Price
		}
		if p.Price > max {
			max = p.Price
		}
	}
	avg := sum / float64(len(price))

	return &model.AggregatedPrice{
		Symbol:       symbol,
		Exchange:     exchange,
		Timestamp:    time.Now(),
		AveragePrice: avg,
		MaxPrice:     max,
		MinPrice:     min,
	}, nil
}
