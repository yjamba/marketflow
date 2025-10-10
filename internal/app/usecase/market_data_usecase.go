package usecase

import (
	"context"
	"marketflow/internal/app/port/input"
	"marketflow/internal/app/port/output"
	"marketflow/internal/core/model"
	"marketflow/internal/core/service"
	"marketflow/internal/infrastructure/concurrency"
	"sync"
)

// MarketDataUseCase implements the market data use cases
type MarketDataUseCase struct {
	storage         output.StorageOutputPort
	cache           output.CacheOutputPort
	liveDataSource  []output.MarketDataSourceOutputPort
	testDataSource  output.DataGeneratorOutputPort
	priceCalculator *service.PriceCalculator
	currentMode     model.DataMode
	mutex           sync.RWMutex
	workerPool      *concurrency.WorkerPool
	fanIn           *concurrency.FanIn
	fanOut          []*concurrency.FanOut
	symbols         []string
	exchangeNames   []string
}

// NewMarketDataUseCase creates a new market data use case
func NewMarketDataUseCase(
	storage output.StorageOutputPort,
	cache output.CacheOutputPort,
	liveDataSource []output.MarketDataSourceOutputPort,
	testDataSource output.DataGeneratorOutputPort,
	symbols []string,
	exchangeNames []string,
) input.MarketDataUseCaseInputPort {

	return &MarketDataUseCase{
		storage:         storage,
		cache:           cache,
		liveDataSource:  liveDataSource,
		testDataSource:  testDataSource,
		priceCalculator: service.NewPriceCalculator(),
		symbols:         symbols,
		exchangeNames:   exchangeNames,
	}
}

// GetSystemStatus retrieves the current system status
func (m *MarketDataUseCase) GetSystemStatus(ctx context.Context) (*model.SystemStatus, error) {
	// Implementation omitted per request
	return nil, nil
}

// SwitchToLiveMode switches the system to live data mode
func (m *MarketDataUseCase) SwitchToLiveMode(ctx context.Context) error {
	// Implementation omitted per request
	return nil
}

// SwitchToTestMode switches the system to test data mode
func (m *MarketDataUseCase) SwitchToTestMode(ctx context.Context) error {
	// Implementation omitted per request
	return nil
}
