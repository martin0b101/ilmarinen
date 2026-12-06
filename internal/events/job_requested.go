package events

type JobRequested struct {
    EventID            string
    JobID              string
    WorkflowExecutionID string
    TaskExecutionID     string
    JobType             string
    Payload             []byte
}