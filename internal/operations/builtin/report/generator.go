package report

import (
	"context"
	"encoding/json"
)


type Generator interface {
	Generate(ctx context.Context, payload GenerateReportPayload) (GenerateReportResult, error)
}

type GenerateReportPayload struct {
    Name   string          `json:"name"`
    Format ReportFormat    `json:"format"`
    Data   json.RawMessage `json:"data"`
}

type GenerateReportResult struct {
    StorageKey string `json:"storage_key"`
    Size       int64  `json:"size"`
}