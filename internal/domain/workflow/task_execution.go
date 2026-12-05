package workflow

import "uuid"

type TaskExecution struct {
	ID         string
	WorkflowID string
	TaskID     string
	Status     Status
}

func NewTaskExecution(workflowID string, taskID string) *TaskExecution {
	return &TaskExecution{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		TaskID:     taskID,
		Status:     Pending,
	}
}

func (te *TaskExecution) Start() {
	te.Status = Running
}

func (te *TaskExecution) Complete() {
	te.Status = Completed
}

func (te *TaskExecution) Cancel() {
	te.Status = Canceled
}

func (te *TaskExecution) Fail() {
	te.Status = Failed
}
