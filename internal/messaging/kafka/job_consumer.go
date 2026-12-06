package kafka

import kafkaPkg "github.com/segmentio/kafka-go"


type JobConsumer struct {
	reader *kafkaPkg.Reader
}

