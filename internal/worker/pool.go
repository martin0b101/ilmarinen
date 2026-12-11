package worker

import (
	"context"
	"errors"
	"sync"

	"github.com/martin0b101/ilmarinen/config"
	"github.com/martin0b101/ilmarinen/internal/execution"
	"github.com/martin0b101/ilmarinen/internal/job"
)


type WorkerPool struct {
	workers []*Worker
}

func NewWokerPool(
	cfg config.WorkerConfig, 
	jobService *job.JobService, 
	engine *execution.Engine,
) *WorkerPool {
	workers := make([]*Worker, cfg.Counter)
	for i := range workers {
		workers[i] = NewWorker(engine, jobService)
	}

	return &WorkerPool{
		workers: workers,
	}
}

func (wp *WorkerPool) Start(ctx context.Context) error {
	// TODO: add worker context to be able to shutdown workers
	errCh := make(chan error, len(wp.workers))
	defer close(errCh)

	var wg sync.WaitGroup

	for _, worker := range wp.workers {
		wg.Add(1)
		go func(w *Worker) {
			defer wg.Done()

			err := w.Run(ctx)
			if err != nil{
				// TODO: add identificator for worker in err, 
				// create a new struct for errors.
				errCh <- err
			}
		}(worker)
	}

	wg.Wait()

	var workerErrors []error 
	for wErr := range errCh{
		workerErrors = append(workerErrors, wErr)
	}  

	return errors.Join(workerErrors...)
}

func (wp *WorkerPool) Stop() {
 // TODO: impl this
}