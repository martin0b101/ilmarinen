package orchestrator

import (
	"context"
	"sync"

	executorPkg "github.com/martin0b101/ilmarinen/internal/execution/executor"
	"github.com/martin0b101/ilmarinen/internal/execution/queue"
	"github.com/martin0b101/ilmarinen/internal/execution/worker"
)

type Orchestrator struct {
	workerCount      int
	queueService     *queue.QueueService
	executorRegistry *executorPkg.Registry
}

func NewOrchestrator(workerCount int, queue *queue.QueueService, registry *executorPkg.Registry) *Orchestrator {
	return &Orchestrator{
		workerCount:      workerCount,
		queueService:     queue,
		executorRegistry: registry,
	}
}

func (o *Orchestrator) Run(ctx context.Context) error {
	var wg sync.WaitGroup

	workerErrors := make(chan error, o.workerCount)

	// Start workers
	for i := 0; i < o.workerCount; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			worker := worker.NewWorker(o.queueService, o.executorRegistry)

			if err := worker.Run(ctx); err != nil {
				workerErrors <- err
			}
		}()
	}

	// Wait for all workers, then close the channel
	go func() {
		wg.Wait()
		close(workerErrors)
	}()

	// Collect errors
	for err := range workerErrors {
		if err != nil {
			return err
		}
	}

	return nil
}
