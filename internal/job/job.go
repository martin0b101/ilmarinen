package job

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/martin0b101/ilmarinen/config"
	errPkg "github.com/martin0b101/ilmarinen/internal/errors"
)

const (
	EmailJobType  JobType = "EMAIL"
	ReportJobType JobType = "REPORT"
)

type JobType string

type Job struct {
	id          uuid.UUID
	jobType     JobType
	payload     Payload
	status      JobStatus
	attempts    int
	maxAttempts int
	scheduledAt time.Time
	createdAt   time.Time
	updatedAt   time.Time
	completedAt *time.Time
	retryDelay  time.Duration
}

func NewJob(jobType JobType, payload json.RawMessage, cfg config.JobConfig) *Job {
	jobPayload, err := DecodePayload(jobType, payload)
	if err != nil {
		return nil
	}

	job := &Job{
		id:          uuid.New(),
		jobType:     jobType,
		payload:     jobPayload,
		status:      Pending,
		attempts:    0,
		maxAttempts: cfg.MaxAttempts,
		createdAt:   time.Now(),
		updatedAt:   time.Now(),
		scheduledAt: time.Now(),
		retryDelay:  cfg.RetryDelay,
	}
	return job
}

func (j *Job) Status() JobStatus {
	return j.status
}

func (j *Job) Id() uuid.UUID {
	return j.id
}

func (j *Job) Type() JobType {
	return j.jobType
}

func (j *Job) Payload() Payload {
	return j.payload
}

func (j *Job) Attempts() int {
	return j.attempts
}

func (j *Job) ScheduledAt() time.Time {
	return j.scheduledAt
}

func (j *Job) CompletedAt() *time.Time {
	return j.completedAt
}

func (j *Job) UpdatedAt() time.Time {
	return j.updatedAt
}

func (j *Job) CreatedAt() time.Time {
	return j.createdAt
}

func (j *Job) MaxAttempts() int {
	return j.maxAttempts	
}

func (j *Job) Validate() error {
	if j.id == uuid.Nil {
		return fmt.Errorf("id is empty")
	}

	if j.Type() != EmailJobType || j.Type() != ReportJobType {
		return fmt.Errorf("type is not supported")
	}

	// .. and so on
	return nil
}

func (j *Job) setUpdateAt() {
	j.updatedAt = time.Now()
}

func (j *Job) setCompletedAt() {
	now := time.Now()
	j.completedAt = &now
}

func (j *Job) setBackOffTime() {
	backoffTime := j.retryDelay * time.Duration(1<<(j.attempts-1))
	j.scheduledAt = time.Now().Add(backoffTime)
}

func (j *Job) setStatus(status JobStatus) error {
	err := j.validateTransition(status)
	if err != nil {
		return err
	}
	j.status = status
	j.setUpdateAt()
	if status == Completed {
		j.setCompletedAt()
	}
	return nil
}

func (j *Job) validateTransition(nextStatus JobStatus) error {
	validTranstions := statusTransition[j.status]
	if !slices.Contains(validTranstions, nextStatus) {
		return fmt.Errorf("transition from %s to %s is not valid", j.status, nextStatus)
	}
	return nil
}

func (j *Job) Complete() error {
	return j.setStatus(Completed)
}
func (j *Job) Cancel() error {
	return j.setStatus(Canceled)
}
func (j *Job) Fail() error {
	return j.setStatus(Failed)
}

func (j *Job) Start() error {
	if j.attempts >= j.maxAttempts {
		return fmt.Errorf("too many attempts to start")
	}
	err := j.setStatus(Running)
	if err != nil {
		return err
	}
	j.attempts += 1
	return nil
}

func (j *Job) Retry() error {
	if j.attempts == 0 {
		return fmt.Errorf("no execution was attempted")
	}
	if j.attempts >= j.maxAttempts {
		return errPkg.ErrMaxRetries
	}
	err := j.setStatus(Pending)
	if err != nil {
		return err
	}
	j.setBackOffTime()
	return nil
}

type JobState struct {
	ID          uuid.UUID
	Type        JobType
	Payload     Payload
	Status      JobStatus
	Attempts    int
	MaxAttempts int
	ScheduledAt time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
}

func RestoreJob(state JobState) (*Job, error) {
	if state.ID == uuid.Nil {
		return nil, fmt.Errorf("job ID cannot be empty")
	}

	if state.MaxAttempts <= 0 {
		return nil, fmt.Errorf("max attempts must be greater than zero")
	}

	if state.Attempts < 0 || state.Attempts > state.MaxAttempts {
		return nil, fmt.Errorf("invalid job attempts")
	}

	if state.Payload == nil {
		return nil, fmt.Errorf("job payload cannot be nil")
	}

	return &Job{
		id:          state.ID,
		jobType:     state.Type,
		payload:     state.Payload,
		status:      state.Status,
		attempts:    state.Attempts,
		maxAttempts: state.MaxAttempts,
		scheduledAt: state.ScheduledAt,
		createdAt:   state.CreatedAt,
		updatedAt:   state.UpdatedAt,
		completedAt: state.CompletedAt,
	}, nil
}

func DecodePayload(jobType JobType, payload json.RawMessage) (Payload, error) {
	if jobType == EmailJobType {
		var emailPayload EmailPayload
		err := json.Unmarshal(payload, &emailPayload)
		if err != nil {
			return nil, err
		}
		return &emailPayload, nil
	}
	if jobType == ReportJobType {
		var reportPayload ReportPayload
		err := json.Unmarshal(payload, &reportPayload)
		if err != nil {
			return nil, err
		}
		return &reportPayload, nil
	}
	return nil, fmt.Errorf("not a valid job type")
}
