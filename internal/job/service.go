package job

import (
	"context"
	"encoding/json"
)

type JobService struct {
	repo JobRepository
}

func NewJobService(repo JobRepository) *JobService {
	return &JobService{
		repo: repo,
	}
}

func (s *JobService) Create(jobType string, payload json.RawMessage, ) error {

	// job := NewJob(jobType, payload, )

	return nil
}
func (s *JobService) ClaimNext(ctx context.Context) (*Job, error) {
	return s.repo.ClaimNext(ctx)
}
func (s *JobService) Complete(ctx context.Context, jobId string) error {
	return nil
}
func (s *JobService) Fail(ctx context.Context, jobId string) error {
	return nil
}