package pdf

import (
	"context"
	"fmt"
	"time"

	"github.com/martin0b101/ilmarinen/internal/operations/builtin/report"
)

var _ report.Generator = (*PdfGenerator)(nil)

type PdfGenerator struct {}

func NewPdfGenerator() *PdfGenerator{
	return &PdfGenerator{}
}

// Generate implements [Generator].
func (p *PdfGenerator) Generate(ctx context.Context, payload report.GenerateReportPayload) (report.GenerateReportResult, error) {
	fmt.Printf("Generating %s report....\n", payload.Name)
	time.Sleep(60 * time.Second)
	return report.GenerateReportResult{
		StorageKey: "/s3/data/report.pdf",
	}, nil
}
