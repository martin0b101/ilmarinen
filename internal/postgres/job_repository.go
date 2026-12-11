package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/martin0b101/ilmarinen/internal/job"
)

type JobRepository struct {
	db *sql.DB
}

func NewJobRepository(db *sql.DB) *JobRepository {
	return &JobRepository{
		db: db,
	}
}

func (jr *JobRepository) ClaimNext(ctx context.Context) (*job.Job, error) {
	query := `
		SELECT
			id,
			operation_type,
			execution_type,
			payload,
			status,
			attempts,
			max_attempts,
			retry_delay,
			scheduled_at,
			created_at,
			updated_at,
			started_at,
			completed_at
		FROM jobs
		WHERE status = 'PENDING'
		AND scheduled_at <= NOW()
		ORDER BY scheduled_at ASC, created_at ASC
		LIMIT 1;
	`

	var retryDelay string
	result := &job.Job{}

	err := jr.db.QueryRowContext(ctx, query).Scan(
		&result.ID,
		&result.JobType,
		&result.JobExecutionType,
		&result.Payload,
		&result.Status,
		&result.Attempts,
		&result.MaxAttempts,
		&retryDelay,
		&result.ScheduledAt,
		&result.CreatedAt,
		&result.UpdatedAt,
		&result.StartedAt,
		&result.CompletedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, job.ErrNoJobsAvailable
		}

		return nil, fmt.Errorf("claim next job: %w", err)
	}

	result.RetryDelay, err = time.ParseDuration(retryDelay)
	if err != nil {
		return nil, fmt.Errorf("parse retry delay: %w", err)
	}

	return result, nil
}

func (jr *JobRepository) Create(ctx context.Context, j *job.Job) error {
	query := `
		INSERT INTO jobs (
			id,
			operation_type,
			execution_type,
			payload,
			status,
			attempts,
			max_attempts,
			retry_delay,
			scheduled_at,
			created_at,
			updated_at,
			started_at,
			completed_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`

	_, err := jr.db.ExecContext(
		ctx,
		query,
		j.ID,
		j.JobType,
		j.JobExecutionType,
		j.Payload,
		j.Status,
		j.Attempts,
		j.MaxAttempts,
		j.RetryDelay.String(),
		j.ScheduledAt,
		j.CreatedAt,
		j.UpdatedAt,
		j.StartedAt,
		j.CompletedAt,
	)

	if err != nil {
		return fmt.Errorf("create job: %w", err)
	}

	return nil
}

func (jr *JobRepository) GetByID(ctx context.Context, id uuid.UUID) (*job.Job, error) {
	query := `
		SELECT
			id,
			operation_type,
			execution_type,
			payload,
			status,
			attempts,
			max_attempts,
			retry_delay,
			scheduled_at,
			created_at,
			updated_at,
			started_at,
			completed_at
		FROM jobs
		WHERE id = $1
	`

	j := &job.Job{}

	var retryDelay string

	err := jr.db.QueryRowContext(ctx, query, id).Scan(
		&j.ID,
		&j.JobType,
		&j.JobExecutionType,
		&j.Payload,
		&j.Status,
		&j.Attempts,
		&j.MaxAttempts,
		&retryDelay,
		&j.ScheduledAt,
		&j.CreatedAt,
		&j.UpdatedAt,
		&j.StartedAt,
		&j.CompletedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("job with ID %s not found: %w", id, job.ErrJobNotFound)
		}

		return nil, fmt.Errorf("get job by ID: %w", err)
	}

	j.RetryDelay, err = time.ParseDuration(retryDelay)
	if err != nil {
		return nil, fmt.Errorf("parse retry delay: %w", err)
	}

	return j, nil
}

func (jr *JobRepository) Update(ctx context.Context, id uuid.UUID, j *job.Job) error {
	query := `
		UPDATE jobs
		SET
			status = $1,
			attempts = $2,
			retry_delay = $3,
			scheduled_at = $4,
			updated_at = $5,
			started_at = $6,
			completed_at = $7
		WHERE id = $8
	`

	result, err := jr.db.ExecContext(
		ctx,
		query,
		j.Status,
		j.Attempts,
		j.RetryDelay.String(),
		j.ScheduledAt,
		j.UpdatedAt,
		j.StartedAt,
		j.CompletedAt,
		id,
	)

	if err != nil {
		return fmt.Errorf("update job: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("job with ID %s not found: %w", id, job.ErrJobNotFound)
	}

	return nil
}

var _ job.JobRepository = (*JobRepository)(nil)
