package workflows

import (
	"context"

	"github.com/martin0b101/ilmarinen/internal/events"
)


type JobPublisher interface {
	PublishJobRequested(ctx context.Context, event events.JobRequested) error
}