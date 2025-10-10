package generator

import (
	"context"
	"math/rand/v2"
	"sync"
	"time"

	"marketflow/internal/core/model"
)

// DataGenerator implements the data generator port for synthetic market data
type DataGenerator struct {
	name       string
	outChan    chan *model.PriceUpdate
	running    bool
	mutex      sync.RWMutex
	cancelFunc context.CancelFunc
	symbols    []string
	baseValues map[string]float64
}

// NewDataGenerator creates a new data generator
func NewDataGenerator(name string, symbols []string) *DataGenerator {
	return &DataGenerator{
		name:       name,
		symbols:    symbols,
		outChan:    make(chan *model.PriceUpdate, 100),
		baseValues: make(map[string]float64),
	}
}

// Start starts the data generator
func (g *DataGenerator) Start(ctx context.Context) error {
	g.mutex.Lock()
	if g.running {
		g.mutex.Unlock()
		return nil
	}
	g.running = true
	ctx, cancel := context.WithCancel(ctx)
	g.cancelFunc = cancel
	g.mutex.Unlock()

	go g.startGenerating(ctx)
	return nil
}

// Stop stops the data generator
func (g *DataGenerator) Stop(ctx context.Context) error {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	if !g.running {
		return nil
	}
	g.cancelFunc()
	g.running = false
	return nil
}

// GetStatus returns the status of the data generator
func (g *DataGenerator) GetStatus(ctx context.Context) (*model.ExchangeStatus, error) {
	g.mutex.RLock()
	defer g.mutex.RUnlock()

	status := &model.ExchangeStatus{
		Name:      g.name,
		Connected: g.running, // true, если генератор запущен
		Port:      0,         // генератор синтетический, поэтому порта может не быть
	}

	return status, nil
}

// Subscribe sets up a channel to receive synthetic price updates
func (g *DataGenerator) Subscribe(ctx context.Context) (<-chan *model.PriceUpdate, error) {
	return g.outChan, nil
}

// startGenerating starts generating synthetic market data
func (g *DataGenerator) startGenerating(ctx context.Context) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			close(g.outChan)
			return
		case <-ticker.C:
			for _, symbol := range g.symbols {
				update := g.generatePriceUpdate(symbol)
				g.outChan <- update
			}
		}
	}
}

// generatePriceUpdate generates a synthetic price update
func (g *DataGenerator) generatePriceUpdate(symbol string) *model.PriceUpdate {
	base := g.baseValues[symbol]
	if base == 0 {
		base = 100.0
		g.baseValues[symbol] = base
	}
	change := (rand.Float64() - 0.5) * 2 // -1..+1
	price := base + change
	g.baseValues[symbol] = price

	return &model.PriceUpdate{
		Symbol:    symbol,
		Price:     price,
		Timestamp: time.Now(),
		Exchange:  g.name,
	}
}
