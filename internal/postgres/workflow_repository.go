package postgres

import (
	"context"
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
func (w *WorkflowRepository) CreateWorkflow(ctx context.Context, workflow *workflow.Workflow) error {
	 query := `
        INSERT INTO workflows (
            id,
            name,
            description
        )
        VALUES ($1, $2, $3)
    `

    _, err := w.db.ExecContext(
        ctx,
        query,
        workflow.ID,
        workflow.Name,
        workflow.Description,
    )

    return err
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
