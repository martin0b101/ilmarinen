package job

import (
	"context"

	"github.com/google/uuid"
)


type JobRepository interface {
	Create(ctx context.Context, job *Job) error
	Update(ctx context.Context, id uuid.UUID, job *Job) error
	ClaimNext(ctx context.Context) (*Job, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Job, error)
}