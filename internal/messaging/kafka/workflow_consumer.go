package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/martin0b101/ilmarinen/internal/events"
	"github.com/martin0b101/ilmarinen/internal/application/workflows"

	kafkaPkg "github.com/segmentio/kafka-go"
)


type WorkflowConsumer struct {
	reader  *kafkaPkg.Reader
	handler workflows.WorkflowHandler
}

func NewWorkflowConsumer(
	brokers []string,
	handler workflows.WorkflowHandler,
) *WorkflowConsumer {
	return &WorkflowConsumer{
		reader:  newReader(brokers, "jobs.results", "workflow-service"),
		handler: handler,
	}
}

func newReader(brokers []string, topic, groupID string) *kafkaPkg.Reader {
	return kafkaPkg.NewReader(kafkaPkg.ReaderConfig{
		Brokers: brokers,
		Topic:   topic,
		GroupID: groupID,
	})
}

func (c *WorkflowConsumer) Start(ctx context.Context) error {
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}

		var event events.JobResult

		if err := json.Unmarshal(msg.Value, &event); err != nil {
			return err
		}

		switch event.Status {
		case "completed":
			err = c.handler.HandleJobCompleted(ctx, event)
		case "failed":
			err = c.handler.HandleJobFailed(ctx, event)
		default:
			return fmt.Errorf("unknown job status: %s", event.Status)
		}

		if err != nil {
			return err
		}

		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			return err
		}
	}
}

func (c *WorkflowConsumer) Close() error {
	return c.reader.Close()
}
