package jobs

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
)

// JobSubmitter is the application-facing capability used by the HTTP API to
// submit jobs. The execution queue satisfies this interface structurally.
type JobSubmitter interface {
	Enqueue(ctx context.Context, jobType string, payload json.RawMessage) (uuid.UUID, error)
}
