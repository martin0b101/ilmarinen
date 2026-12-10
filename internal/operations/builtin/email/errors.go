package email

import "errors"

var (
    ErrRecipientRequired = errors.New("recipient is required")
    ErrSubjectRequired   = errors.New("subject is required")
)