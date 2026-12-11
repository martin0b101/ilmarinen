package job

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/martin0b101/ilmarinen/config"
)

type JobService struct {
	repo JobRepository
}

func NewJobService(repo JobRepository) *JobService {
	return &JobService{
		repo: repo,
	}
}

func (s *JobService) Create(ctx context.Context, cfg config.JobConfig, params CreateJobParams) error {
	job := NewJob(
		params.JobType, 
		params.Payload, 
		cfg, 
		params.JobExecutionType, 
		params.ScheduledAt,
	)

	err := s.repo.Create(ctx, job)
	if err != nil {
		return err
	}

	return nil
}


func (s *JobService) ClaimNext(ctx context.Context) (*Job, error) {
	job, err := s.repo.ClaimNext(ctx)
	if err != nil {
		if errors.Is(err, ErrNoJobsAvailable){
			return nil, nil
		}

		return nil, err
	}

	err = job.Start()
	if err != nil {
		return nil, err
	}

	err = s.repo.Update(ctx, job.ID, job)
	if err != nil {
		return nil, err
	}

	return job, nil
}

// TODO: change jobId to uuid.
func (s *JobService) Complete(ctx context.Context, jobId string) error {

	id, err := uuid.Parse(jobId)
	if err != nil {
		return err
	}
	job, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	err = job.Complete()
	if err != nil{
		return err
	}

	err = s.repo.Update(ctx, id, job)
	if err != nil {
		return err
	}
	return nil
}

//TODO: change to accept the error. so we can store it
func (s *JobService) Fail(ctx context.Context, jobId string) error {
	id, err := uuid.Parse(jobId)
	if err != nil {
		return err
	}
	job, err := s.repo.GetByID(ctx, id)

	err = job.Fail()
	if err != nil{
		return err
	}

	err = s.repo.Update(ctx, id, job)
	if err != nil {
		return err
	}
	return nil
}