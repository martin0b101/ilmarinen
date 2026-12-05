package workflow

import (
	"time"
	"uuid"
)

type WorkflowExecution struct {
	ID           string
	WorkflowID   string
	Status       Status
	StartedAt    *time.Time
	CompletedAt  *time.Time
	ErrorMessage string
}

func NewExecution(workflowID string) *WorkflowExecution {
	return &WorkflowExecution{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		Status:     Pending,
	}
}

func (e *WorkflowExecution) Start() {
	now := time.Now()
	e.StartedAt = &now
	e.Status = Running
}

func (e *WorkflowExecution) Complete() {
	now := time.Now()
	e.CompletedAt = &now
	e.Status = Completed
}

func (e *WorkflowExecution) Cancel() {
	now := time.Now()
	e.CompletedAt = &now
	e.Status = Canceled
}

func (e *WorkflowExecution) Fail(errorMessage string) {
	now := time.Now()
	e.CompletedAt = &now
	e.Status = Failed
	e.ErrorMessage = errorMessage
}
