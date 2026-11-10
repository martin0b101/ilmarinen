package executor

import (
	"fmt"

	jobPkg "github.com/martin0b101/ilmarinen/internal/job"
)


type Registry struct {
	executors map[jobPkg.JobType]Executor
}

func NewRegistry() *Registry {
	return &Registry{
		executors: make(map[jobPkg.JobType]Executor),
	}
}

func (r *Registry) Register(jobType jobPkg.JobType, executor Executor) error {
	 if _, exists := r.executors[jobType]; exists {
        return fmt.Errorf("executor already registered for job type %s", jobType)
    }
    r.executors[jobType] = executor
    return nil
}


func (r *Registry) Get(jobType jobPkg.JobType) (Executor, error){
	executor, ok := r.executors[jobType]
	if !ok{
		return nil, fmt.Errorf("executor not registered for job type %s", jobType)
	}
	return executor, nil
} 