package execution

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/martin0b101/ilmarinen/internal/job"
)

type Engine struct {
	executors map[job.ExecutionType]Executor
}

func NewEngine(executors ...Executor) (*Engine, error) {
	registredExecutors := make(map[job.ExecutionType]Executor)
	for _, executor := range executors {
		if executor == nil {
			return nil, fmt.Errorf("executor nil")
		}
		executorType := executor.Type()
		registredExecutors[executorType] = executor
	}
	return &Engine{
		executors: registredExecutors,
	}, nil
}


func (e *Engine) Execute(ctx context.Context, job *job.Job) (json.RawMessage, error) {
	executor, ok := e.executors[job.JobExecutionType]
	if !ok {
		return nil, fmt.Errorf("executor does not exist")
	}
	return executor.Execute(ctx, job)
}
