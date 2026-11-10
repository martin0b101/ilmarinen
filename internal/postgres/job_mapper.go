package postgres

import (
	jobPkg "github.com/martin0b101/ilmarinen/internal/job"
	"github.com/martin0b101/ilmarinen/internal/model"
)


func toDomain(m model.JobModel) (*jobPkg.Job, error){
	jobType := jobPkg.JobType(m.Type)
	payload, err := jobPkg.DecodePayload(jobType, m.Payload)
	if err != nil{
		return nil, err
	}
	return jobPkg.RestoreJob(jobPkg.JobState{
        ID:          m.ID,
        Type:        jobType,
        Status:      jobPkg.JobStatus(m.Status),
        Attempts:    m.Attempts,
        MaxAttempts: m.MaxAttempts,
        ScheduledAt: m.ScheduledAt,
        CreatedAt:   m.CreatedAt,
        UpdatedAt:   m.UpdatedAt,
        CompletedAt: m.CompletedAt,
        Payload:     payload,
    })
}

func toModel(job *jobPkg.Job) (model.JobModel, error){
	return model.JobModel{}, nil
}

