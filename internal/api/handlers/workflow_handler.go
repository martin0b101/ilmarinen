package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/martin0b101/ilmarinen/internal/domain/workflow"
)

type WorkflowHandler struct {
	workflow *workflow.Workflow
}

func NewWorkflowHandler() *WorkflowHandler {
	return &WorkflowHandler{}
}

type CreateWorkflowRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateWorkflowResponse struct {
	ID string `json:"id"`
}

func (h *WorkflowHandler) CreateWorkflow(w http.ResponseWriter, r *http.Request) {
	var req CreateWorkflowRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON request", http.StatusBadRequest)
		return
	}

	workflow := workflow.NewWorkflow(req.Name, req.Description)
	response := CreateWorkflowResponse{
		ID: workflow.ID,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		return
	}
}
