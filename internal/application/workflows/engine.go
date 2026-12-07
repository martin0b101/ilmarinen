package workflows

import (
	"context"
	"encoding/json"

	workflowPkg "github.com/martin0b101/ilmarinen/internal/domain/workflow"
	"github.com/martin0b101/ilmarinen/internal/events"
	"github.com/martin0b101/ilmarinen/internal/repository"
)

type WorkflowHandler interface {
	HandleJobCompleted(
		ctx context.Context,
		event events.JobResult,
	) error

	HandleJobFailed(
		ctx context.Context,
		event events.JobResult,
	) error
}

type WorkflowEngine struct {
	repository repository.WorkflowRepository
	queue JobEnqueuer
	producer JobPublisher
}

var _ WorkflowHandler = (*WorkflowEngine)(nil)

func NewWorkflowEngine(repository repository.WorkflowRepository, queue JobEnqueuer, producer JobPublisher) *WorkflowEngine {
	return &WorkflowEngine{
		repository: repository,
		queue: queue,
		producer: producer,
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

// HandleJobCompleted implements [kafka.WorkflowHandler].
func (we *WorkflowEngine) HandleJobCompleted(ctx context.Context, event events.JobResult) error {
	panic("unimplemented")
}

// HandleJobFailed implements [kafka.WorkflowHandler].
func (we *WorkflowEngine) HandleJobFailed(ctx context.Context, event events.JobResult) error {
	panic("unimplemented")
}
