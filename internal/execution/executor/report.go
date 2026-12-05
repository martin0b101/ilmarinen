package executor

import (
	"context"
	"fmt"

	pkgJob "github.com/martin0b101/ilmarinen/internal/domain/job"
	"github.com/martin0b101/ilmarinen/internal/operations/report"
)

var _ Executor = (*ReportExecutor)(nil)

type ReportExecutor struct {
	PdfGenerator report.PdfGenerator
}

// Execute implements [Executor].
func (r *ReportExecutor) Execute(ctx context.Context, job *pkgJob.Job) error {

	payload, ok := job.Payload().(*pkgJob.ReportPayload)
	if !ok {
		return fmt.Errorf("paylod in incorrect format")
	}
	_, err := r.PdfGenerator.Generate(ctx, payload.ReportId)
	if err != nil {
		return err
	}
	return nil
}
