package domain

import "time"

type PriceUpdate struct {
	Symbol    string  `json:"symbol"`
	Price     float64 `json:"price"`
	Timestamp int64   `json:"timestamp"` // приходит в миллисекундах
	Exchange  string  `json:"-"`
}

func (p PriceUpdate) Time() time.Time {
	return time.UnixMilli(p.Timestamp)
}
