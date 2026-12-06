package a2a

// TaskState values of the A2A v1.0 TaskState enum.
const (
	TaskStateUnspecified = "TASK_STATE_UNSPECIFIED"
	TaskStateSubmitted   = "TASK_STATE_SUBMITTED"
	TaskStateWorking     = "TASK_STATE_WORKING"
	TaskStateCompleted   = "TASK_STATE_COMPLETED"
	TaskStateFailed      = "TASK_STATE_FAILED"
	TaskStateCanceled    = "TASK_STATE_CANCELED"
	// This agent's tasks never take these states.
	TaskStateInputRequired = "TASK_STATE_INPUT_REQUIRED"
	TaskStateRejected      = "TASK_STATE_REJECTED"
	TaskStateAuthRequired  = "TASK_STATE_AUTH_REQUIRED"
)

// a2a-x402 metadata a paid task reports its settlement under, in its final status message.
const (
	X402PaymentStatusKey       = "x402.payment.status"
	X402PaymentReceiptsKey     = "x402.payment.receipts"
	X402PaymentStatusCompleted = "payment-completed"
)

// Task is the ProtoJSON of an A2A v1.0 Task.
type Task struct {
	Id        string     `json:"id"`
	ContextId string     `json:"contextId"`
	Status    TaskStatus `json:"status"`
	Artifacts []Artifact `json:"artifacts,omitempty"`
}

type TaskStatus struct {
	State     string   `json:"state"`
	Message   *Message `json:"message,omitempty"`
	Timestamp string   `json:"timestamp"`
}

type Artifact struct {
	ArtifactId string `json:"artifactId"`
	Parts      []Part `json:"parts"`
}
