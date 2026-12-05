package job

import (
	"encoding/json"
	"fmt"
)

type Payload interface {
	Validate() error
}

type EmailPayload struct {
	To      string
	Subject string
	Body    string
}

func NewEmailPayload(payload json.RawMessage) (*EmailPayload, error) {
	if payload == nil {
		return nil, fmt.Errorf("paylod is empty")
	}
	var email EmailPayload
	err := json.Unmarshal(payload, &email)
	if err != nil {
		return nil, err
	}

	err = email.Validate()
	if err != nil {
		return nil, err
	}

	return &email, nil
}

func (ep *EmailPayload) Validate() error {
	return nil
}

type ReportPayload struct {
	ReportId string
}

func NewReportPayload(payload json.RawMessage) (*ReportPayload, error) {
	if payload == nil {
		return nil, fmt.Errorf("paylod is empty")
	}
	var report ReportPayload
	err := json.Unmarshal(payload, &report)
	if err != nil {
		return nil, err
	}

	err = report.Validate()
	if err != nil {
		return nil, err
	}

	return &report, nil
}

func (rp *ReportPayload) Validate() error {
	return nil
}
