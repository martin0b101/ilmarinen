package operations

import (
	"context"
	"encoding/json"
)


type Operation interface {
	Type() string

	Validate(payload json.RawMessage) error

	Execute(ctx context.Context, payload json.RawMessage) (json.RawMessage, error)
}