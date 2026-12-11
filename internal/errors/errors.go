package errors

import "errors"

var ErrMaxRetries = errors.New("max retries")

var ErrTaskDependencyNotFound = errors.New("task dependency not found")
var ErrTaskCircularDependency = errors.New("circular dependency detected")
