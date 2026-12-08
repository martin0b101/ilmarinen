package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/martin0b101/ilmarinen/internal/application/workflows"
)

type WorkflowHandler struct {
	workflowService *workflows.Service
}

func NewWorkflowHandler(workflowService *workflows.Service) *WorkflowHandler {
	return &WorkflowHandler{
		workflowService: workflowService,
	}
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

	
	workflow, err := h.workflowService.CreateWorkflow(r.Context(), req.Name, req.Description)
	if err != nil{
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	response := CreateWorkflowResponse{
		ID: workflow.ID,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		return
	}
}
