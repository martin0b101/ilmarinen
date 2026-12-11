package job

import (
	"encoding/json"
	"time"
)


type CreateJobParams struct {
	JobType string
	JobExecutionType ExecutionType
	Payload json.RawMessage
	ScheduledAt *time.Time
}