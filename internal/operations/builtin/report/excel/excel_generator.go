package excel

import (
	"context"
	"fmt"
	"time"

	"github.com/martin0b101/ilmarinen/internal/operations/builtin/report"
)

type ExcelGenerator struct {
}

func NewExcelGenerator() *ExcelGenerator {
	return &ExcelGenerator{}
}

// Generate implements [report.Generator].
func (e *ExcelGenerator) Generate(ctx context.Context, payload report.GenerateReportPayload) (report.GenerateReportResult, error) {
	fmt.Println("Generatin excel...")
	time.Sleep(30 * time.Second)
	return report.GenerateReportResult{
		StorageKey: "s3:/soemthing.xls",
		Size: 240,
	}, nil
}

var _ report.Generator = (*ExcelGenerator)(nil)
