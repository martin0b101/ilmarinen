package kafka

import (
	"context"
	"github.com/martin0b101/ilmarinen/internal/application/jobs"
	"github.com/martin0b101/ilmarinen/internal/application/workflows"
	"github.com/martin0b101/ilmarinen/internal/events"
	kafkaPkg "github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafkaPkg.Writer
}

// PublishJobCompleted implements [jobs.JobResultPublisher].
func (p *Producer) PublishJobCompleted(ctx context.Context, event events.JobRequested) error {
	panic("unimplemented")
}

// PublishJobFailed implements [jobs.JobResultPublisher].
func (p *Producer) PublishJobFailed(ctx context.Context, event events.JobFailed) error {
	panic("unimplemented")
}

// PublishJobRequested implements [workflows.JobPublisher].
func (p *Producer) PublishJobRequested(ctx context.Context, event events.JobRequested) error {
	panic("unimplemented")
}

var _ (workflows.JobPublisher) = (*Producer)(nil)
var _ (jobs.JobResultPublisher) = (*Producer)(nil)
