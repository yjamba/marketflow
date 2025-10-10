package model

import (
	"encoding/json"
	"time"
)

// PriceUpdate represents a single price update from an exchange
type PriceUpdate struct {
	Symbol    string    `json:"symbol"`
	Exchange  string    `json:"exchange"`
	Price     float64   `json:"price"`
	Timestamp time.Time `json:"timestamp"`
}

// AggregatedPrice represents an aggregated price record for storage
type AggregatedPrice struct {
	Symbol       string    `json:"symbol"`
	Exchange     string    `json:"exchange"`
	Timestamp    time.Time `json:"timestamp"`
	AveragePrice float64   `json:"average_price"`
	MinPrice     float64   `json:"min_price"`
	MaxPrice     float64   `json:"max_price"`
}

// ExchangeStatus represents the connection status of an exchange
type ExchangeStatus struct {
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
	Port      int    `json:"port"`
}

// SystemStatus represents the overall system status
type SystemStatus struct {
	Mode           string           `json:"mode"`
	Exchanges      []ExchangeStatus `json:"exchanges"`
	RedisAvailable bool             `json:"redis_available"`
	DbAvailable    bool             `json:"db_available"`
	ActiveWorkers  int              `json:"active_workers"`
	StartTime      time.Time        `json:"start_time"`
	LastUpdateTime time.Time        `json:"last_update_time"`
}

// DataMode represents the mode of operation (live or test)
type DataMode string

const (
	LiveMode DataMode = "live"
	TestMode DataMode = "test"
)

func ParsePriceUpdate(data []byte) (*PriceUpdate, error) {
	var pu PriceUpdate
	err := json.Unmarshal(data, &pu)
	if err != nil {
		return nil, err
	}

	return &pu, nil
}
