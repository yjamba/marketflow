package concurrency

import (
	"context"
	"sync"

	"marketflow/internal/core/model"
)

// FanOut distributes work from a single input channel to multiple workers
type FanOut struct {
	inputChannel  <-chan *model.PriceUpdate
	outputChannel chan *model.PriceUpdate
	workerCount   int
	wg            sync.WaitGroup
}

// NewFanOut creates a new fan-out distributor
func NewFanOut(input <-chan *model.PriceUpdate, workerCount int) *FanOut {
	// Implementation omitted per request
	return &FanOut{
		inputChannel: input,
		workerCount:  workerCount,
	}
}

// Start starts the fan-out process
func (f *FanOut) Start(ctx context.Context) {
	f.wg.Add(f.workerCount)
	for i := 0; i < f.workerCount; i++ {
		go func() {
			defer f.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case update, ok := <-f.inputChannel:
					if !ok {
						return
					}
					f.outputChannel <- update
				}
			}
		}()
	}
	go func() {
		f.wg.Wait()
		close(f.outputChannel)
	}()
}

// Stop stops the fan-out process
func (f *FanOut) Stop() {
	f.wg.Wait()
}

// Output returns the output channel
func (f *FanOut) Output() <-chan *model.PriceUpdate {
	return f.outputChannel
}
