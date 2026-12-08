package api

import (
	"github.com/go-chi/chi/v5"
	"github.com/martin0b101/ilmarinen/internal/api/handlers"
	"github.com/martin0b101/ilmarinen/internal/application/workflows"
	"github.com/martin0b101/ilmarinen/internal/execution/queue"
)

func registerRoutes(router chi.Router, queueService *queue.QueueService, workflowService *workflows.Service) {
    router.Post("/jobs", handlers.NewJobHandler(queueService).CreateJob)
    router.Post("/workflows", handlers.NewWorkflowHandler(workflowService).CreateWorkflow)
}
