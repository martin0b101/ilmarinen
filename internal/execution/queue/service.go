package queue

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/martin0b101/ilmarinen/config"
	jobPkg "github.com/martin0b101/ilmarinen/internal/domain/job"
	errPkg "github.com/martin0b101/ilmarinen/internal/errors"
	"github.com/martin0b101/ilmarinen/internal/events"

	"github.com/martin0b101/ilmarinen/internal/repository"
)

type JobHandler interface {
	HandleJobRequested(ctx context.Context, event events.JobRequested) error
}

type QueueService struct {
	jobRepository repository.JobRepository
	jobCfg        *config.JobConfig
}

func NewQueueService(jobRepository repository.JobRepository, config *config.JobConfig) *QueueService {
	return &QueueService{
		jobRepository: jobRepository,
		jobCfg:        config,
	}
}

func (q *QueueService) Enqueue(ctx context.Context, jobType string, payload json.RawMessage) (uuid.UUID, error) {
	jobObj := jobPkg.NewJob(jobPkg.JobType(jobType), payload, *q.jobCfg)
	return jobObj.Id(), q.jobRepository.Create(ctx, jobObj)
}

func (q *QueueService) ClaimNext(ctx context.Context) (*jobPkg.Job, error) {
	return q.jobRepository.ClaimNext(ctx)
}

func (q *QueueService) Complete(ctx context.Context, job *jobPkg.Job) error {
	err := job.Complete()
	if err != nil {
		return err
	}
	return q.jobRepository.Update(ctx, job.Id(), job)
}

func (q *QueueService) Retry(ctx context.Context, job *jobPkg.Job) error {
	err := job.Retry()
	if err != nil {
		if errors.Is(err, errPkg.ErrMaxRetries) {
			return q.Fail(ctx, job)
		}
		return err
	}
	return q.jobRepository.Update(ctx, job.Id(), job)
}

func (q *QueueService) Fail(ctx context.Context, job *jobPkg.Job) error {
	err := job.Fail()
	if err != nil {
		return err
	}
	return q.jobRepository.Update(ctx, job.Id(), job)
}


// HandleJobRequested implements [JobHandler].
func (q *QueueService) HandleJobRequested(ctx context.Context, event events.JobRequested) error {
	_, err := q.Enqueue(ctx, event.JobType, event.Payload)
	if err != nil {
		return err
	}
	// Do something with the returned ID, e.g., publish an event
	return nil
}
