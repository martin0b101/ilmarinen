package grpc

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/martin0b101/ilmarinen/config"
	ilmarinenv1 "github.com/martin0b101/ilmarinen/gen/ilmarinen/v1"
	"github.com/martin0b101/ilmarinen/internal/job"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
)


type JobHandler struct {
	ilmarinenv1.UnimplementedJobServiceServer
	jobService *job.JobService
	cfg *config.JobConfig
}


func NewJobHandler(jobService *job.JobService, cfg *config.JobConfig) *JobHandler{
	return &JobHandler{
		jobService: jobService,
		cfg: cfg,
	}
}

func (h *JobHandler) CreateJob(ctx context.Context, req *ilmarinenv1.CreateJobRequest) (*ilmarinenv1.CreateJobResponse, error){

	executionType, err := ExecutionTypeFromProto(req.JobExecutionType)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "executionType is invalid")
	}

	payload, err := protojson.Marshal(req.Payload)
	if payload == nil {
		fmt.Println("payload is nil idk why")
	}
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid payload")
	}

	params := job.CreateJobParams{
		JobType: req.JobType,
		JobExecutionType: *executionType,
		Payload: json.RawMessage(payload),
		ScheduledAt: new(time.Now()),
	}

	err = h.jobService.Create(ctx, *h.cfg, params)
	if err != nil {
		return nil, status.Error(codes.Internal, "error while creating job")
	}
	
	return nil, nil
}

func (h *JobHandler) GetJob(ctx context.Context, req *ilmarinenv1.GetJobRequest) (*ilmarinenv1.GetJobResponse, error){
	return nil, nil
}

func (h *JobHandler) ListJobs(ctx context.Context, req *ilmarinenv1.ListJobsRequest) (*ilmarinenv1.ListJobsResponse, error){
	return nil, nil
}

var _ ilmarinenv1.JobServiceServer = (*JobHandler)(nil)