package native

import (
	"context"
	"encoding/json"

	"github.com/martin0b101/ilmarinen/internal/execution"
	"github.com/martin0b101/ilmarinen/internal/job"
	"github.com/martin0b101/ilmarinen/internal/operations"
)


type NativeExecutor struct {
	registry *operations.Registry
}


func NewNativeExecutor(registry *operations.Registry) *NativeExecutor {
	return &NativeExecutor{
		registry: registry,
	}
}

var _ execution.Executor = (*NativeExecutor)(nil)

func (ne *NativeExecutor) Type() job.ExecutionType {
	return job.ExecutionNative
}

func (ne *NativeExecutor) Execute(ctx context.Context, job *job.Job) (json.RawMessage, error) {
	operation, err := ne.registry.Get(job.JobType)
	if err != nil{
		return nil, err
	}

	err = operation.Validate(job.Payload)
	if err != nil {
		return nil, err
	}
	
	result, err := operation.Execute(ctx, job.Payload)
	if err != nil {
		return nil, err
	}
	return result, nil
}