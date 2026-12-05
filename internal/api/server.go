package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/martin0b101/ilmarinen/internal/api/handlers"
	"github.com/martin0b101/ilmarinen/internal/execution/queue"
)

type Server struct {
	server *http.Server
}

func NewServer(address string, port int, queueService *queue.QueueService) *Server {
	router := chi.NewRouter()

	s := &Server{
		server: &http.Server{
			Addr:         fmt.Sprintf("%s:%d", address, port),
			Handler:      router,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
	}

	s.registerRoutes(router, queueService)

	return s
}

func (s *Server) registerRoutes(router chi.Router, queueService *queue.QueueService) {
	jobHandler := handlers.NewJobHandler(queueService)

	router.Route("/jobs", func(r chi.Router) {
		r.Post("/", jobHandler.CreateJob)
	})

	router.Route("/workflows", func(r chi.Router) {
		workflowHandler := handlers.NewWorkflowHandler()
		r.Post("/", workflowHandler.CreateWorkflow)
	})
}

func (s *Server) Start() error {
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
