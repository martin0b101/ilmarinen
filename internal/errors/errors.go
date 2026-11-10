package errors

import "errors"

var ErrNoJobsAvailable = errors.New("no jobs available")
var ErrMaxRetries = errors.New("max retries")
