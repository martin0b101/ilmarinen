package worker

import (
	"context"
	"time"

	"github.com/martin0b101/ilmarinen/internal/execution"
	"github.com/martin0b101/ilmarinen/internal/job"
)

type Worker struct {
	jobService      *job.JobService
	executionEngine *execution.Engine
}

func NewWorker(executionEngine *execution.Engine, jobService *job.JobService) *Worker {
	return &Worker{
		jobService:      jobService,
		executionEngine: executionEngine,
	}
}

func (w *Worker) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		job, err := w.jobService.ClaimNext(ctx)

		if err != nil {
			return err
		}

		if job == nil {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
				continue
			}
		}

		_, err = w.executionEngine.Execute(ctx, job)

		if err != nil {
			failErr := w.jobService.Fail(ctx, job.ID.String())
			if failErr != nil{
				return failErr
			}
			continue
		}

		err = w.jobService.Complete(ctx, job.ID.String())
		if err != nil {
			return err
		}
	}
}
