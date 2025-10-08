package usecase

import (
	"context"
	"sync"
	"time"

	"marketflow/internal/app/port/input"
	"marketflow/internal/app/port/output"
	"marketflow/internal/core/model"
)

// MarketDataUseCase implements the market data use cases
type MarketDataUseCase struct {
	storage        output.StorageOutputPort
	cache          output.CacheOutputPort
	liveDataSource []output.MarketDataSourceOutputPort
	testDataSource output.DataGeneratorOutputPort
	currentMode    model.DataMode
	mutex          sync.RWMutex
	workerPool     *WorkerPool
	fanIn          *FanIn
	fanOut         []*FanOut
	symbols        []string
	exchangeNames  []string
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
		storage:        storage,
		cache:          cache,
		liveDataSource: liveDataSource,
		testDataSource: testDataSource,
		symbols:        symbols,
		exchangeNames:  exchangeNames,
	}
}

// GetLatestPrice retrieves the latest price for a symbol
func (m *MarketDataUseCase) GetLatestPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error) {
	lastprice, err := m.cache.GetLatestPrice(ctx, symbol)
	if err != nil {
		return nil, err
	}
	return lastprice, nil
}

// GetLatestPriceFromExchange retrieves the latest price for a symbol from a specific exchange
func (m *MarketDataUseCase) GetLatestPriceFromExchange(ctx context.Context, exchange, symbol string) (*model.PriceUpdate, error) {
	lastprice, err := m.cache.GetLatestPriceFromExchange(ctx, exchange, symbol)
	if err != nil {
		return lastprice, err
	}
	price, err := m.storage.GetLatestPriceFromExchange(ctx, exchange, symbol)
	if err != nil {
		return nil, err
	}
	return price, nil

}

// GetHighestPrice retrieves the highest price for a symbol over the default period
func (m *MarketDataUseCase) GetHighestPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error) {
	price, err := m.cache.GetPricesForPeriod(ctx, symbol, 5*time.Minute)
	if err != nil {
		return nil, err
	}

	if len(price) == 0 {
		return nil, nil
	}
	 highest := price[0]
	 for _, p := range price {
		if p.Price > highest.Price {
			highest = p
		}
	 }
	return highest, nil

}

// GetHighestPriceFromExchange retrieves the highest price for a symbol from a specific exchange
func (m *MarketDataUseCase) GetHighestPriceFromExchange(ctx context.Context, exchange, symbol string) (*model.PriceUpdate, error) {
	// Implementation omitted per request
	return nil, nil
}

// GetHighestPriceForPeriod retrieves the highest price for a symbol within a specified duration
func (m *MarketDataUseCase) GetHighestPriceForPeriod(ctx context.Context, symbol string, duration time.Duration) (*model.PriceUpdate, error) {
	// Implementation omitted per request
	return nil, nil
}

// GetHighestPriceFromExchangeForPeriod retrieves the highest price for a symbol from a specific exchange within a duration
func (m *MarketDataUseCase) GetHighestPriceFromExchangeForPeriod(ctx context.Context, exchange, symbol string, duration time.Duration) (*model.PriceUpdate, error) {
	// Implementation omitted per request
	return nil, nil
}

// GetLowestPrice retrieves the lowest price for a symbol over the default period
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

// GetAveragePrice retrieves the average price for a symbol over the default period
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

// WorkerPool handles concurrent processing of market data
type WorkerPool struct {
	workers       int
	jobChan       chan *model.PriceUpdate
	resultChan    chan *model.PriceUpdate
	workerWg      sync.WaitGroup
	batchInterval time.Duration
	batchSize     int
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(workers, batchSize int, batchInterval time.Duration) *WorkerPool {
	// Implementation omitted per request
	return nil
}

// Start starts the worker pool
func (w *WorkerPool) Start(ctx context.Context) {
	// Implementation omitted per request
}

// Stop stops the worker pool
func (w *WorkerPool) Stop() {
	// Implementation omitted per request
}

// Submit submits a job to the worker pool
func (w *WorkerPool) Submit(job *model.PriceUpdate) {
	// Implementation omitted per request
}

// Results returns a channel of results
func (w *WorkerPool) Results() <-chan *model.PriceUpdate {
	// Implementation omitted per request
	return nil
}

// FanIn aggregates data from multiple sources
type FanIn struct {
	inputChannels []<-chan *model.PriceUpdate
	outputChannel chan *model.PriceUpdate
	wg            sync.WaitGroup
}

// NewFanIn creates a new fan-in aggregator
func NewFanIn(inputs []<-chan *model.PriceUpdate) *FanIn {
	// Implementation omitted per request
	return nil
}

// Start starts the fan-in process
func (f *FanIn) Start(ctx context.Context) {
	// Implementation omitted per request
}

// Stop stops the fan-in process
func (f *FanIn) Stop() {
	// Implementation omitted per request
}

// Output returns the output channel
func (f *FanIn) Output() <-chan *model.PriceUpdate {
	// Implementation omitted per request
	return nil
}

// FanOut distributes data to multiple workers
type FanOut struct {
	inputChannel  <-chan *model.PriceUpdate
	outputChannel chan *model.PriceUpdate
	workerCount   int
	wg            sync.WaitGroup
}

// NewFanOut creates a new fan-out distributor
func NewFanOut(input <-chan *model.PriceUpdate, workerCount int) *FanOut {
	// Implementation omitted per request
	return nil
}

// Start starts the fan-out process
func (f *FanOut) Start(ctx context.Context) {
	// Implementation omitted per request
}

// Stop stops the fan-out process
func (f *FanOut) Stop() {
	// Implementation omitted per request
}

// Output returns the output channel
func (f *FanOut) Output() <-chan *model.PriceUpdate {
	// Implementation omitted per request
	return nil
}
