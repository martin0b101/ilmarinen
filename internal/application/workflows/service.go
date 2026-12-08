package workflows

import (
	"context"

	"github.com/martin0b101/ilmarinen/internal/domain/workflow"
	"github.com/martin0b101/ilmarinen/internal/repository"
)


type Service struct {
	repo repository.WorkflowRepository
}

func NewService(repo repository.WorkflowRepository) *Service{
	return &Service{
		repo: repo,
	}
}

func (s *Service) CreateWorkflow(ctx context.Context, name, description string) (*workflow.Workflow, error){
	newWorkflow := workflow.NewWorkflow(name, description)
	err := s.repo.CreateWorkflow(ctx, newWorkflow)
	if err != nil {
		return nil, err
	}
	return newWorkflow, nil
}