package workflow

import (
	"github.com/martin0b101/ilmarinen/internal/errors"
)

type DAGResolver struct {
}

func NewDAGResolver() *DAGResolver {
	return &DAGResolver{}
}

func (dr *DAGResolver) Validate(workflow *Workflow) error {
	tasksDependencies := make(map[string][]string)

	for _, task := range workflow.Tasks {
		tasksDependencies[task.ID] = task.Dependencies
	}

	for _, task := range workflow.Tasks {
		for _, dependencyID := range task.Dependencies {
			if _, exists := tasksDependencies[dependencyID]; !exists {
				return errors.ErrTaskDependencyNotFound
			}
		}
	}

	visiting := make(map[string]bool)
	visited := make(map[string]bool)

	for _, task := range workflow.Tasks {
		if err := dr.dfs(
			tasksDependencies,
			task.ID,
			visiting,
			visited,
		); err != nil {
			return err
		}
	}

	return nil
}

func (r *DAGResolver) dfs(
	tasksDependencies map[string][]string,
	taskID string,
	visiting map[string]bool,
	visited map[string]bool,
) error {
	if visited[taskID] {
		return nil
	}

	if visiting[taskID] {
		return errors.ErrTaskCircularDependency
	}

	visiting[taskID] = true

	for _, dependencyID := range tasksDependencies[taskID] {
		if err := r.dfs(
			tasksDependencies,
			dependencyID,
			visiting,
			visited,
		); err != nil {
			return err
		}
	}

	delete(visiting, taskID)
	visited[taskID] = true

	return nil
}

func (r *DAGResolver) GetReadyTasks(
	tasks []Task,
	taskExecutions []*TaskExecution,
) []Task {
	readyTasks := []Task{}

	// Index executions by workflow task ID.
	executionsByTaskID := make(map[string]TaskExecution)

	for _, execution := range taskExecutions {
		executionsByTaskID[execution.TaskID] = *execution
	}

	for _, task := range tasks {
		execution, exists := executionsByTaskID[task.ID]
		if !exists {
			continue
		}

		// Skip tasks that are not pending.
		if execution.Status != Pending {
			continue
		}

		// Check whether all dependencies have completed.
		allDependenciesCompleted := true

		for _, dependencyID := range task.Dependencies {
			dependencyExecution, exists := executionsByTaskID[dependencyID]

			if !exists || dependencyExecution.Status != Completed {
				allDependenciesCompleted = false
				break
			}
		}

		if allDependenciesCompleted {
			readyTasks = append(readyTasks, task)
		}
	}

	return readyTasks
}
