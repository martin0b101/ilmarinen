package job

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/martin0b101/ilmarinen/config"
)

type Job struct {
	ID               uuid.UUID
	JobType          string
	JobExecutionType ExecutionType
	Payload          json.RawMessage
	Status           JobStatus

	Attempts int

	MaxAttempts int
	RetryDelay  time.Duration

	ScheduledAt time.Time

	CreatedAt time.Time
	UpdatedAt time.Time

	StartedAt   *time.Time
	CompletedAt *time.Time
}

func NewJob(
	jobType string,
	payload json.RawMessage,
	cfg config.JobConfig,
	exectionType ExecutionType,
	scheduledAt *time.Time,
) *Job {
	now := time.Now()

	if scheduledAt == nil {
		scheduledAt = &now
	}

	return &Job{
		ID:      uuid.New(),
		JobType: jobType,
		JobExecutionType: exectionType,
		Payload: payload,
		Status:  Pending,

		Attempts:    0,
		MaxAttempts: cfg.MaxAttempts,
		RetryDelay:  cfg.RetryDelay,

		ScheduledAt: *scheduledAt,

		CreatedAt: now,
		UpdatedAt: now,
	}
}

func (j *Job) Start() error {
	if j.Status != Pending {
		return ErrJobNotPending
	}

	if j.Attempts >= j.MaxAttempts {
		return ErrMaxAttemptsReached
	}
	now := time.Now()
	j.Attempts += 1
	j.Status = Running
	j.StartedAt = &now
	j.markAsUpdated()
	return nil
}

func (j *Job) Fail() error {
	if j.Status != Running {
		return ErrJobAlreadyRunning
	}

	if j.Attempts < j.MaxAttempts {
		j.retry()
		return nil
	}

	j.Status = Failed
	j.markAsUpdated()
	return nil
}

func (j *Job) Complete() error {
	if j.Status != Running {
		return ErrJobNotRunning
	}

	now := time.Now()
	j.Status = Completed
	j.markAsUpdated()

	j.CompletedAt = &now
	return nil
}

func (j *Job) markAsUpdated() {
	j.UpdatedAt = time.Now()
}

func (j *Job) retry() {
	j.Status = Pending
	j.ScheduledAt = time.Now().Add(j.RetryDelay)
	j.markAsUpdated()
}