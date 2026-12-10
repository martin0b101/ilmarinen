package smtp

import (
	"context"
	"fmt"
	"time"

	"github.com/martin0b101/ilmarinen/internal/operations/builtin/email"
)

var _ email.Sender = (*SmtpSender)(nil)

type SmtpSender struct {
}

func NewSmtpSender() *SmtpSender {
	return &SmtpSender{}
}

// Send implements [Sender].
func (s *SmtpSender) Send(ctx context.Context, to string, subject string, body string) error {
	fmt.Printf("Sending msg to: %s\n", to)
	time.Sleep(30 * time.Second)
	fmt.Printf("Email to %s send.\n", to)
	return nil
}
