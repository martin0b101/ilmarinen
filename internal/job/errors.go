package job

import "errors"

var (
    ErrJobAlreadyRunning = errors.New("job is already running")
	ErrJobNotRunning = errors.New("job is not running")
    ErrJobNotPending     = errors.New("job is not pending")
    ErrMaxAttemptsReached = errors.New("maximum attempts reached")
)