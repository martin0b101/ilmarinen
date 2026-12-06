package kafka

import kafkaPkg "github.com/segmentio/kafka-go"

type WorkflowConsumer struct {
	reader *kafkaPkg.Reader
}

