package execution

import (
	"context"
	"encoding/json"

	"github.com/martin0b101/ilmarinen/internal/job"
)


type Executor interface {
	Type() job.ExecutionType
	Execute(ctx context.Context, job *job.Job) (json.RawMessage, error)
}