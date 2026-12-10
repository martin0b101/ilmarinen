package worker

import (
	"context"

	"github.com/martin0b101/ilmarinen/internal/execution"
	"github.com/martin0b101/ilmarinen/internal/job"
)


type Worker struct {
	jobService *job.JobService
	executionEngine *execution.Engine 
}

func NewWorker(executionEngine *execution.Engine, jobService *job.JobService) *Worker{
	return &Worker{
		jobService: jobService,
		executionEngine: executionEngine,
	}
}

func (w *Worker) Run(ctx context.Context) error {
	job, err := w.jobService.ClaimNext(ctx)

	_, err = w.executionEngine.Execute(ctx, job)
	if err != nil{
		return err
	}
	return nil
}