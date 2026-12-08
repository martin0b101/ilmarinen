package repository

import (
	"context"

	"github.com/martin0b101/ilmarinen/internal/domain/workflow"
)

type WorkflowRepository interface {
	CreateWorkflow(ctx context.Context, workflow *workflow.Workflow) error
	GetWorkflowByID(id string) (*workflow.Workflow, error)
	UpdateWorkflow(workflow *workflow.Workflow) error
	DeleteWorkflow(id string) error
}
