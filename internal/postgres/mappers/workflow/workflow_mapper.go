package workflow

import (
	"github.com/martin0b101/ilmarinen/internal/domain/workflow"
	"github.com/martin0b101/ilmarinen/internal/postgres/model"
)


func toDomain(model model.WorkflowModel) workflow.Workflow{
	return workflow.Workflow{}
}

func toModel(workflowDomain workflow.Workflow) model.WorkflowModel{
	return model.WorkflowModel{}
}