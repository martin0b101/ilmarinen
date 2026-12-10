package email

import (
	"context"
	"encoding/json"
	"github.com/martin0b101/ilmarinen/internal/operations"
)

const SendEmailType = "email.send"

type SendEmailPayload struct {
    To      string `json:"to"`
    Subject string `json:"subject"`
    Body    string `json:"body"`
}

type EmailSender struct {
	sender Sender
}

func NewEmailSender(sender Sender) *EmailSender{
	return &EmailSender{
		sender: sender,
	}
}

// Execute implements [operations.Operation].
func (e *EmailSender) Execute(ctx context.Context, payload json.RawMessage) (json.RawMessage, error) {
	var emailPayload SendEmailPayload
	
	err := json.Unmarshal(payload, &emailPayload)
	if err != nil {
		return nil, err
	}

	err = e.sender.Send(ctx, emailPayload.To, emailPayload.Subject, emailPayload.Body)
	if err != nil{
		return nil, err
	}
	return nil, nil
}

// Type implements [operations.Operation].
func (e *EmailSender) Type() string {
	return SendEmailType
}

// Validate implements [operations.Operation].
func (e *EmailSender) Validate(payload json.RawMessage) error {
	var input SendEmailPayload
	
	err := json.Unmarshal(payload, &input)
	if err != nil {
		return err
	}

	if input.To == "" {
		return ErrRecipientRequired
	}

	if input.Subject == "" {
		return ErrSubjectRequired
	}

	return nil
}



var _ (operations.Operation) = (*EmailSender)(nil)
