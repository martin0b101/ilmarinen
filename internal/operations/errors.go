package operations

import "errors"


var ErrOperationNotFound = errors.New("operation not found")
var ErrOperationAlreadyRegistered = errors.New("operation already registered")