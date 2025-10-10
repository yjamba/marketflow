package service

import (
	"errors"
	"time"

	"marketflow/internal/core/model"
)

var (
	ErrNoPriceData = errors.New("no price data available")
)

// PriceCalculator provides domain logic for price calculations
type PriceCalculator struct{}

// NewPriceCalculator creates a new price calculator
func NewPriceCalculator() *PriceCalculator {
	return &PriceCalculator{}
}

// CalculateAggregatedPrice calculates average, min, and max prices from a list of price updates
func (pc *PriceCalculator) CalculateAggregatedPrice(prices []*model.PriceUpdate, symbol, exchange string) (*model.AggregatedPrice, error) {
	if len(prices) == 0 {
		return nil, ErrNoPriceData
	}

	var sum float64
	min := prices[0].Price
	max := prices[0].Price

	for _, p := range prices {
		sum += p.Price
		if p.Price < min {
			min = p.Price
		}
		if p.Price > max {
			max = p.Price
		}
	}

	avg := sum / float64(len(prices))

	return &model.AggregatedPrice{
		Symbol:       symbol,
		Exchange:     exchange,
		Timestamp:    time.Now(),
		AveragePrice: avg,
		MinPrice:     min,
		MaxPrice:     max,
	}, nil
}

// FindHighestPrice finds the highest price from a list of price updates
func (pc *PriceCalculator) FindHighestPrice(prices []*model.PriceUpdate) (*model.PriceUpdate, error) {
	if len(prices) == 0 {
		return nil, ErrNoPriceData
	}

	highest := prices[0]
	for _, p := range prices {
		if p.Price > highest.Price {
			highest = p
		}
	}

	return highest, nil
}

// FindLowestPrice finds the lowest price from a list of price updates
func (pc *PriceCalculator) FindLowestPrice(prices []*model.PriceUpdate) (*model.PriceUpdate, error) {
	if len(prices) == 0 {
		return nil, ErrNoPriceData
	}

	lowest := prices[0]
	for _, p := range prices {
		if p.Price < lowest.Price {
			lowest = p
		}
	}

	return lowest, nil
}
