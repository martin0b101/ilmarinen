package workflows

import (
	"context"
	"encoding/json"

	workflowPkg "github.com/martin0b101/ilmarinen/internal/domain/workflow"
)

type WorkflowEngine struct {
	queue JobEnqueuer
}

func NewWorkflowEngine(queue JobEnqueuer) *WorkflowEngine {
	return &WorkflowEngine{
		queue: queue,
	}
}

func (we *WorkflowEngine) StartWorkflow(workflow *workflowPkg.Workflow) error {
	workflowExecuter := workflowPkg.NewExecution(workflow.ID)
	workflowExecuter.Start()

	dagResolver := workflowPkg.NewDAGResolver()
	err := dagResolver.Validate(workflow)
	if err != nil {
		return err
	}

	tasksExecutions := make([]*workflowPkg.TaskExecution, 0, len(workflow.Tasks))
	for _, task := range workflow.Tasks {
		taskExecuter := workflowPkg.NewTaskExecution(workflow.ID, task.ID)
		tasksExecutions = append(tasksExecutions, taskExecuter)
	}

	taksToExecute := dagResolver.GetReadyTasks(workflow.Tasks, tasksExecutions)

	for _, task := range taksToExecute {
		taskExecuter := workflowPkg.NewTaskExecution(workflow.ID, task.ID)
		taskExecuter.Start()

		we.queue.Enqueue(context.Background(), task.JobType, json.RawMessage(*task.Payload))

	}

	return nil
}
