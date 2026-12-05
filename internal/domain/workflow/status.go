package workflow

const (
	Pending Status = "PENDING_WORKFLOW"
	// Ready    Status = "READY_WORKFLOW"
	Running   Status = "RUNNING_WORKFLOW"
	Completed Status = "COMPLETED_WORKFLOW"
	Canceled  Status = "CANCELED_WORKFLOW"
	Failed    Status = "FAILED_WORKFLOW"
)

type Status string
