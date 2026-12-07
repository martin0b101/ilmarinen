package postgres

import (
	"database/sql"

	"github.com/martin0b101/ilmarinen/internal/domain/workflow"
	"github.com/martin0b101/ilmarinen/internal/repository"
)

type WorkflowRepository struct {
	db *sql.DB
}

func NewWorkflowRepository(db *sql.DB) *WorkflowRepository {
	return &WorkflowRepository{db: db}
}

// CreateWorkflow implements [repository.WorkflowRepository].
func (w *WorkflowRepository) CreateWorkflow(workflow *workflow.Workflow) error {
	panic("unimplemented")
}

// DeleteWorkflow implements [repository.WorkflowRepository].
func (w *WorkflowRepository) DeleteWorkflow(id string) error {
	panic("unimplemented")
}

// GetWorkflowByID implements [repository.WorkflowRepository].
func (w *WorkflowRepository) GetWorkflowByID(id string) (*workflow.Workflow, error) {
	panic("unimplemented")
}

// UpdateWorkflow implements [repository.WorkflowRepository].
func (w *WorkflowRepository) UpdateWorkflow(workflow *workflow.Workflow) error {
	panic("unimplemented")
}

var _ repository.WorkflowRepository = (*WorkflowRepository)(nil)
