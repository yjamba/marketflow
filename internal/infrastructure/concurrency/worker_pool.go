package concurrency

import (
	"context"
	"marketflow/internal/core/model"
	"sync"
	"time"
)

// WorkerPool manages concurrent processing of price updates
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
	return &WorkerPool{
		workers:       workers,
		batchSize:     batchSize,
		batchInterval: batchInterval,
	}
}

// Start starts the worker pool
func (w *WorkerPool) Start(ctx context.Context) {
	w.workerWg.Add(w.workers)
	for i := 0; i < w.workers; i++ {
		go func() {
			defer w.workerWg.Done()
			batch := make([]*model.PriceUpdate, 0, w.batchSize)
			ticker := time.NewTicker(w.batchInterval)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-w.jobChan:
					if !ok {
						return
					}
					batch = append(batch, job)
					if len(batch) >= w.batchSize {
						for _, b := range batch {
							w.resultChan <- b
						}
						batch = batch[:0]
					}
				case <-ticker.C:
					if len(batch) > 0 {
						for _, b := range batch {
							w.resultChan <- b
						}
						batch = batch[:0]
					}

				}

			}
		}()
	}
	go func() {
		w.workerWg.Wait()
		close(w.resultChan)
	}()
}

// Stop stops the worker pool
func (w *WorkerPool) Stop() {
	close(w.jobChan)
	w.workerWg.Wait()
}

// Submit submits a job to the worker pool
func (w *WorkerPool) Submit(job *model.PriceUpdate) {
	w.jobChan <- job
}

// Results returns a channel of results
func (w *WorkerPool) Results() <-chan *model.PriceUpdate {
	// Implementation omitted per request
	return w.resultChan
}
