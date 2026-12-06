package interfaces

import (
	"context"
	"encoding/json"
	"time"

	payment_enums "github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
)

// A2ATaskState names follow A2A's task states.
type A2ATaskState string

const (
	A2ATaskStateSubmitted A2ATaskState = "submitted"
	A2ATaskStateWorking   A2ATaskState = "working"
	A2ATaskStateCompleted A2ATaskState = "completed"
	A2ATaskStateFailed    A2ATaskState = "failed"
	A2ATaskStateCanceled  A2ATaskState = "canceled"
)

// A2ATask is a response its owner asked for, driven in the background in ConversationId.
type A2ATask struct {
	Id             string
	OwnerId        string
	ConversationId string
	State          A2ATaskState
	Input          A2ATaskInput
	Result         *A2ATaskResult
	Error          *string
	FinishedAt     *time.Time
	UpdatedAt      time.Time
}

// A2ATaskInput is what an A2A task answers; Payment settles once it is done.
type A2ATaskInput struct {
	Instructions string           `json:"instructions,omitempty"`
	Model        string           `json:"model,omitempty"`
	Inputs       []A2ATaskMessage `json:"inputs"`
	Payment      *A2ATaskPayment  `json:"payment,omitempty"`
}

type A2ATaskMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// A2ATaskPayment is the payment verified at submit.
type A2ATaskPayment struct {
	Method       payment_enums.PaymentMethod `json:"method"`
	Payload      json.RawMessage             `json:"payload"`
	Requirements json.RawMessage             `json:"requirements"`
}

// A2ATaskResult's PaymentReceipt is empty for a free task.
type A2ATaskResult struct {
	Completed      bool            `json:"completed"`
	Reply          string          `json:"reply"`
	PaymentReceipt json.RawMessage `json:"paymentReceipt,omitempty"`
}

// A2ATaskFilter pages one owner's tasks; nil fields match every task.
type A2ATaskFilter struct {
	OwnerId        string
	ConversationId *string
	State          *A2ATaskState
	// UpdatedAfter is inclusive.
	UpdatedAfter *time.Time
	Offset       int
	Limit        int
}

// A2ATaskResolverInterface keeps A2A tasks for the jobs that drive them.
type A2ATaskResolverInterface interface {
	// CreateOnce returns the task already stored under the same Id, created false, instead of a second one.
	CreateOnce(ctx context.Context, task *A2ATask) (stored *A2ATask, created bool, err error)
	// Get returns nil when ownerId has no task under id.
	Get(ctx context.Context, id string, ownerId string) (*A2ATask, error)
	// List pages the filter's tasks, most recently updated first, with the total the filter matches.
	List(ctx context.Context, filter *A2ATaskFilter) ([]A2ATask, int64, error)
	// RequestCancel cancels ownerId's submitted task or flags a working one; false when unknown, completed or failed.
	RequestCancel(ctx context.Context, id string, ownerId string) (bool, error)
}
