package jobs

import (
	"context"

	"github.com/martin0b101/ilmarinen/internal/events"
)

type JobResultPublisher interface {
	PublishJobCompleted(ctx context.Context, event events.JobResult) error
	PublishJobFailed(ctx context.Context, event events.JobResult) error
}
