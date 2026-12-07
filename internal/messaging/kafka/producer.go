package kafka

import (
	"context"
	"encoding/json"

	"github.com/segmentio/kafka-go"

	"github.com/martin0b101/ilmarinen/internal/application/jobs"
	"github.com/martin0b101/ilmarinen/internal/application/workflows"
	"github.com/martin0b101/ilmarinen/internal/events"
)

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(brokers []string) *Producer {
	return &Producer{
		writer: &kafka.Writer{
			Addr:     kafka.TCP(brokers...),
			Balancer: &kafka.LeastBytes{},
		},
	}
}

func (p *Producer) publish(
	ctx context.Context,
	topic string,
	event any,
) error {
	value, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return p.writer.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Value: value,
	})
}

func (p *Producer) PublishJobRequested(
	ctx context.Context,
	event events.JobRequested,
) error {
	return p.publish(ctx, "jobs.requested", event)
}

func (p *Producer) PublishJobCompleted(
	ctx context.Context,
	event events.JobResult,
) error {
	return p.publish(ctx, "jobs.results", event)
}

func (p *Producer) PublishJobFailed(
	ctx context.Context,
	event events.JobResult,
) error {
	return p.publish(ctx, "jobs.results", event)
}

func (p *Producer) Close() error {
	return p.writer.Close()
}

var (
	_ workflows.JobPublisher  = (*Producer)(nil)
	_ jobs.JobResultPublisher = (*Producer)(nil)
)
