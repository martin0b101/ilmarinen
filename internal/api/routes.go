package api

import (
	"github.com/go-chi/chi/v5"
	"github.com/martin0b101/ilmarinen/internal/api/handlers"
	"github.com/martin0b101/ilmarinen/internal/execution/queue"
)

func registerRoutes(router chi.Router, queueService *queue.QueueService) {
	router.Route("/jobs", func(r chi.Router) {
		jobHandler := handlers.NewJobHandler(queueService)
		r.Post("/", jobHandler.CreateJob)
	})

	router.Route("/workflows", func(r chi.Router) {
		workflowHandler := handlers.NewWorkflowHandler()
		r.Post("/", workflowHandler.CreateWorkflow)
	})
}
