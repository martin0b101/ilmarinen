package workflows

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
)

// JobEnqueuer is the only job-queue capability the workflow application needs.
// The application depends on this contract, not on the concrete queue package.
type JobEnqueuer interface {
	Enqueue(ctx context.Context, jobType string, payload json.RawMessage) (uuid.UUID, error)
}
