package responses

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	"github.com/google/uuid"
)

// HandleA2AMessageResponse is the /internal/a2a body: the JSON-RPC answer for the caller, and what the gateway bills.
type HandleA2AMessageResponse struct {
	// Response holds a SendMessageResult, a Task or a ListTasksResult, or a JSON-RPC error.
	Response a2a.Response `json:"response"`
	// TurnServed means the call ran a turn or created its task: only those are paid for.
	TurnServed bool `json:"turnServed"`
	// PaymentReceipt is the settle response of a paid turn that ran; a task settles later.
	PaymentReceipt json.RawMessage `json:"paymentReceipt,omitempty" swaggertype:"object"`
}

func (r *HandleA2AMessageResponse) FromTurn(
	request *requests.HandleA2AMessageRequest,
	result *interfaces.ResponseTurnResult,
) {
	r.Response = a2a.Response{
		JsonRpc: "2.0",
		Id:      request.Id,
		Result: &a2a.SendMessageResult{
			Message: &a2a.Message{
				MessageId: uuid.NewString(),
				Role:      a2a.RoleAgent,
				Parts:     []a2a.Part{{Text: result.Reply}},
				ContextId: result.ConversationKey,
			},
		},
	}
	r.TurnServed = true
	r.PaymentReceipt = result.PaymentReceipt
}

// FromSubmittedTask charges only the call that created the task; a resubmission is free.
func (r *HandleA2AMessageResponse) FromSubmittedTask(
	request *requests.HandleA2AMessageRequest,
	task *interfaces.A2ATask,
	created bool,
) {
	r.Response = a2a.Response{
		JsonRpc: "2.0",
		Id:      request.Id,
		Result:  &a2a.SendMessageResult{Task: r.toTask(task)},
	}
	r.TurnServed = created
}

func (r *HandleA2AMessageResponse) FromTask(request *requests.HandleA2AMessageRequest, task *interfaces.A2ATask) {
	r.Response = a2a.Response{JsonRpc: "2.0", Id: request.Id, Result: r.toTask(task)}
}

// FromTaskPage hands out the next page number as nextPageToken while tasks remain.
func (r *HandleA2AMessageResponse) FromTaskPage(
	request *requests.HandleA2AMessageRequest,
	filter *interfaces.A2ATaskFilter,
	tasks []interfaces.A2ATask,
	total int64,
) {
	result := &a2a.ListTasksResult{
		Tasks:     make([]a2a.Task, 0, len(tasks)),
		PageSize:  filter.Limit,
		TotalSize: int(total),
	}
	for i := range tasks {
		task := r.toTask(&tasks[i])
		if !request.Params.IncludeArtifacts {
			task.Artifacts = nil
		}
		result.Tasks = append(result.Tasks, *task)
	}
	if int64(filter.Offset+len(tasks)) < total {
		result.NextPageToken = strconv.Itoa(filter.Offset/filter.Limit + 2)
	}
	r.Response = a2a.Response{JsonRpc: "2.0", Id: request.Id, Result: result}
}

// toTask puts the answer in an artifact, a failure or receipts in the status message, where a2a-x402 reads them.
func (r *HandleA2AMessageResponse) toTask(response *interfaces.A2ATask) *a2a.Task {
	task := &a2a.Task{
		Id:        response.Id,
		ContextId: response.ConversationId,
		Status: a2a.TaskStatus{
			State:     r.taskState(response.State),
			Timestamp: response.UpdatedAt.UTC().Format(time.RFC3339),
		},
	}

	result := response.Result
	completed := response.State == interfaces.A2ATaskStateCompleted && result != nil
	if completed {
		task.Artifacts = []a2a.Artifact{{ArtifactId: response.Id, Parts: []a2a.Part{{Text: result.Reply}}}}
	}
	switch {
	case response.Error != nil:
		task.Status.Message = r.statusMessage(task, *response.Error)
	case completed && len(result.PaymentReceipt) > 0:
		task.Status.Message = r.statusMessage(task, "Payment settled.")
		task.Status.Message.Metadata = map[string]any{
			a2a.X402PaymentStatusKey: a2a.X402PaymentStatusCompleted,
			// a2a-x402 keeps a payment's receipts as a history.
			a2a.X402PaymentReceiptsKey: []json.RawMessage{result.PaymentReceipt},
		}
	}
	return task
}

func (r *HandleA2AMessageResponse) taskState(state interfaces.A2ATaskState) string {
	switch state {
	case interfaces.A2ATaskStateSubmitted:
		return a2a.TaskStateSubmitted
	case interfaces.A2ATaskStateWorking:
		return a2a.TaskStateWorking
	case interfaces.A2ATaskStateCompleted:
		return a2a.TaskStateCompleted
	case interfaces.A2ATaskStateFailed:
		return a2a.TaskStateFailed
	case interfaces.A2ATaskStateCanceled:
		return a2a.TaskStateCanceled
	default:
		return a2a.TaskStateUnspecified
	}
}

func (r *HandleA2AMessageResponse) statusMessage(task *a2a.Task, text string) *a2a.Message {
	return &a2a.Message{
		MessageId: uuid.NewString(),
		Role:      a2a.RoleAgent,
		Parts:     []a2a.Part{{Text: text}},
		ContextId: task.ContextId,
		TaskId:    task.Id,
	}
}
