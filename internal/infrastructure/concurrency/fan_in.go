package concurrency

import (
	"context"
	"sync"

	"marketflow/internal/core/model"
)

// FanIn aggregates multiple input channels into a single output channel
type FanIn struct {
	inputChannels []<-chan *model.PriceUpdate
	outputChannel chan *model.PriceUpdate
	wg            sync.WaitGroup
}

// NewFanIn creates a new fan-in aggregator
func NewFanIn(inputs []<-chan *model.PriceUpdate) *FanIn {
	return &FanIn{
		inputChannels: inputs,
		outputChannel: make(chan *model.PriceUpdate),
	}
}

// Start starts the fan-in process
func (f *FanIn) Start(ctx context.Context) {
	f.wg.Add(len(f.inputChannels))
	for _, ch := range f.inputChannels {
		go func(c <-chan *model.PriceUpdate) {
			defer f.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case val, ok := <-c:
					if !ok {
						return
					}
					f.outputChannel <- val
				}
			}
		}(ch)
	}
	go func() {
		f.wg.Wait()
		close(f.outputChannel)
	}()
}

// Stop stops the fan-in process
func (f *FanIn) Stop() {
	f.wg.Wait()
}

// Output returns the output channel
func (f *FanIn) Output() <-chan *model.PriceUpdate {
	// Implementation omitted per request
	return f.outputChannel
}
