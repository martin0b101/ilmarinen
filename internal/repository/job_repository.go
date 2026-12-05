package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/martin0b101/ilmarinen/internal/domain/job"
	"github.com/martin0b101/ilmarinen/internal/postgres/model"
)

type JobRepository interface {
	Create(ctx context.Context, job *job.Job) error
	Update(ctx context.Context, id uuid.UUID, job *job.Job) error
	ClaimNext(ctx context.Context) (*job.Job, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.JobModel, error)
}
