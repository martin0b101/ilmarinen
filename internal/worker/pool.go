package worker

import (
	"context"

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

func (wp *WorkerPool) Start(ctx context.Context) {
	for _, worker := range wp.workers {
		go worker.Run(ctx)
	}
}

func (wp *WorkerPool) Stop() {
	
}