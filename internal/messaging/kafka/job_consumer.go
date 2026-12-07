package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/martin0b101/ilmarinen/internal/events"
	"github.com/martin0b101/ilmarinen/internal/execution/queue"
	kafkaPkg "github.com/segmentio/kafka-go"
)

type JobConsumer struct {
    reader  *kafkaPkg.Reader
    handler queue.JobHandler
}

func NewJobConsumer(
    brokers []string,
    handler queue.JobHandler,
) *JobConsumer {
    reader := kafkaPkg.NewReader(kafkaPkg.ReaderConfig{
        Brokers: brokers,
        Topic:   "jobs.requested",
        GroupID: "job-processors",
    })

    return &JobConsumer{
        reader:  reader,
        handler: handler,
    }
}

func (c *JobConsumer) Start(ctx context.Context) error {
    for {
        msg, err := c.reader.FetchMessage(ctx)
        if err != nil {
            if ctx.Err() != nil {
                return nil
            }
            return err
        }

        var event events.JobRequested

        if err := json.Unmarshal(msg.Value, &event); err != nil {
            return fmt.Errorf("decode job request: %w", err)
        }

        if err := c.handler.HandleJobRequested(ctx, event); err != nil {
            return fmt.Errorf("handle job request: %w", err)
        }

        if err := c.reader.CommitMessages(ctx, msg); err != nil {
            return fmt.Errorf("commit job request: %w", err)
        }
    }
}

func (c *JobConsumer) Close() error {
    return c.reader.Close()
}