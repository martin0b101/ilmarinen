package executor

import (
	"context"
	"fmt"

	pkgJob "github.com/martin0b101/ilmarinen/internal/domain/job"
	"github.com/martin0b101/ilmarinen/internal/operations/email"
)

var _ Executor = (*EmailExecutor)(nil)

type EmailExecutor struct {
	Sender *email.SmtpSender
}

func NewEmailExecutor(sender *email.SmtpSender) *EmailExecutor {
	return &EmailExecutor{
		Sender: sender,
	}
}

// Execute implements [Executor].
func (e *EmailExecutor) Execute(ctx context.Context, job *pkgJob.Job) error {
	// unrefrence payload
	payload, ok := job.Payload().(*pkgJob.EmailPayload)
	if !ok {
		return fmt.Errorf("payload in incorrect format")
	}
	return e.Sender.Send(ctx, payload.To, payload.Subject, payload.Body)
}
