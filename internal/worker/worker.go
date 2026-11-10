package worker

import (
	"context"
	"errors"
	"time"

	"github.com/martin0b101/ilmarinen/internal/executor"
	"github.com/martin0b101/ilmarinen/internal/queue"
	errPkg "github.com/martin0b101/ilmarinen/internal/errors"

)


type Worker struct{
	queueService *queue.QueueService
	executorRegistry *executor.Registry
	pollingInterval time.Duration
}

func NewWorker(
	queueService *queue.QueueService, 
	executorRegistry *executor.Registry,
	) *Worker{
	return &Worker{
		queueService: queueService,
		executorRegistry: executorRegistry,
		pollingInterval: 2 * time.Second,
	}
}

func (w *Worker) ProcessNext(ctx context.Context) (bool, error) {
    job, err := w.queueService.ClaimNext(ctx)
    if err != nil {
        if errors.Is(err, errPkg.ErrNoJobsAvailable){
            return false, nil
        }
        return false, err
    }

    if job == nil {
        return false, nil
    }

    executor, err := w.executorRegistry.Get(job.Type())
    if err != nil {
        return false, w.queueService.Fail(ctx, job)
    }

    err = executor.Execute(ctx, job)
	if err != nil{		
		return false, w.queueService.Retry(ctx, job)
	}

	err = w.queueService.Complete(ctx, job)
	if err != nil{
		return false, err
	}
	return true, nil
}

func (w *Worker) Run(ctx context.Context) error {
    for {
        if ctx.Err() != nil {
            return ctx.Err()
        }

        isJobProcessed, err := w.ProcessNext(ctx)
        if err != nil {
            return err
        }

        if isJobProcessed {
            continue
        }

        timer := time.NewTimer(w.pollingInterval)

        select {
        case <-ctx.Done():
            timer.Stop()
            return nil
        case <-timer.C:
        }
    }
}