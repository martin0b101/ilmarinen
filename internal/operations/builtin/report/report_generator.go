package report

import (
	"context"
	"encoding/json"

	"github.com/martin0b101/ilmarinen/internal/operations"
)

const ReportGenerateType = "report.generate"


type ReportGenerator struct{
	pdfGenerator   Generator
    excelGenerator Generator
}

func NewReportGenerator(pdfGenerator, excelGenerator Generator) (*ReportGenerator, error) {
	if pdfGenerator == nil {
        return nil, ErrMissingPDFGenerator
    }

    if excelGenerator == nil {
        return nil, ErrMissingExcelGenerator
    }
	return &ReportGenerator{
		pdfGenerator: pdfGenerator,
		excelGenerator: excelGenerator,
	}, nil
}

// Execute implements [operations.Operation].
func (r *ReportGenerator) Execute(ctx context.Context, payload json.RawMessage) (json.RawMessage, error) {
	var input GenerateReportPayload
	err := json.Unmarshal(payload, &input)
	if err != nil{
		return nil, err
	}

	generator, err := r.generatorFor(input.Format)
	if err != nil {
		return nil, err
	}

	result, err := generator.Generate(ctx, input)
	if err != nil{
		return nil, err
	}
	return json.Marshal(result)
}

// Type implements [operations.Operation].
func (r *ReportGenerator) Type() string {
	return ReportGenerateType
}

// Validate implements [operations.Operation].
func (r *ReportGenerator) Validate(payload json.RawMessage) error {
	var input GenerateReportPayload
	err := json.Unmarshal(payload, &input)
	if err != nil{
		return err
	}

	_, err = r.generatorFor(input.Format)
	if err != nil {
		return err
	}

	if input.Data == nil {
		return ErrInvalidData
	}

	return nil
}

func (r *ReportGenerator) generatorFor(format ReportFormat) (Generator, error) {
    switch format {
    case ReportFormatPDF:
        return r.pdfGenerator, nil

    case ReportFormatExcel:
        return r.excelGenerator, nil

    default:
        return nil, ErrInvalidFormat
    }
}

var _ operations.Operation = (*ReportGenerator)(nil)
