package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/martin0b101/ilmarinen/internal/execution/queue"
)

type JobHandler struct {
	queueService *queue.QueueService
}

func NewJobHandler(service *queue.QueueService) *JobHandler {
	return &JobHandler{
		queueService: service,
	}
}

type CreateJobRequest struct {
	JobType string          `json:"job_type"`
	Payload json.RawMessage `json:"payload"`
}

type CreateJobResponse struct {
	ID string `json:"id"`
}

func (h *JobHandler) CreateJob(w http.ResponseWriter, r *http.Request) {
	var req CreateJobRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON request", http.StatusBadRequest)
		return
	}

	if req.JobType == "" || len(req.Payload) == 0 {
		http.Error(w, "job_type and payload are required", http.StatusBadRequest)
		return
	}

	jobId, err := h.queueService.Enqueue(
		r.Context(),
		req.JobType,
		req.Payload,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := CreateJobResponse{
		ID: jobId.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		// The response has already been sent; log this error.
		return
	}
}
