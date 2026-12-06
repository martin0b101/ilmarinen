package jobs

import (
	"context"

	"github.com/martin0b101/ilmarinen/internal/events"
)


type JobResultPublisher interface {
	PublishJobCompleted(ctx context.Context, event events.JobRequested) error
    PublishJobFailed(ctx context.Context, event events.JobFailed) error
}