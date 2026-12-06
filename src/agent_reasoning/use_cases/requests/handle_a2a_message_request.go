package requests

import (
	"bytes"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/samber/lo"
)

// ListTasks page sizes, per A2A: 50 when unset, at most 100.
const (
	defaultListTasksPageSize = 50
	maxListTasksPageSize     = 100
)

// HandleA2AMessageRequest is the /internal/a2a body: the caller's JSON-RPC call and the gateway's verified payment.
type HandleA2AMessageRequest struct {
	a2a.Request `json:"request"`

	// Payment settles only once a SendMessage turn succeeds.
	Payment *TurnPaymentRequest `json:"payment,omitempty"`
	// Version is the A2A-Version the caller sent, if any.
	Version string `json:"-"`
}

// ValidateEnvelope checks what every method shares: JSON-RPC 2.0, an id, a served A2A version, and any payment.
func (r *HandleA2AMessageRequest) ValidateEnvelope() error {
	if r.JsonRpc != "2.0" {
		return errors.NewJsonRpcError(
			errors.JsonRpcInvalidRequest,
			a2a.ErrorDomain,
			"INVALID_REQUEST",
			`jsonrpc must be "2.0"`,
		)
	}
	if id := bytes.TrimSpace(r.Id); len(id) == 0 || bytes.Equal(id, []byte("null")) {
		return errors.NewJsonRpcError(
			errors.JsonRpcInvalidRequest,
			a2a.ErrorDomain,
			"INVALID_REQUEST",
			"id is required",
		)
	}
	// The spec reads a missing A2A-Version as 0.3; a v1.0 method name says 1.0 well enough.
	version := strings.TrimSpace(r.Version)
	if (version != "" && version != a2a.Version) || r.Method.IsV03() {
		return errors.NewJsonRpcError(
			a2a.VersionNotSupported, a2a.ErrorDomain,
			"VERSION_NOT_SUPPORTED",
			"only A2A "+a2a.Version+" is supported (method names like SendMessage)",
		)
	}
	if r.Payment != nil {
		return r.Payment.ValidateAndSanitize()
	}
	return nil
}

// ValidateAndSanitize checks a SendMessage turn's message.
func (r *HandleA2AMessageRequest) ValidateAndSanitize() error {
	message := &r.Params.Message
	if lo.ContainsBy(message.Parts, func(part a2a.Part) bool { return part.IsNonText() }) {
		return errors.NewJsonRpcError(
			a2a.ContentTypeNotSupported, a2a.ErrorDomain,
			"CONTENT_TYPE_NOT_SUPPORTED",
			"only text parts are supported",
		)
	}
	if strings.TrimSpace(message.MessageId) == "" {
		return errors.NewValidationError("params.message.messageId", "messageId is required")
	}
	// "user" is the A2A 0.3 spelling, still sent by older 6022 callers.
	if message.Role != a2a.RoleUser && message.Role != "user" {
		return errors.NewValidationError("params.message.role", "role must be ROLE_USER")
	}
	if strings.TrimSpace(message.Text()) == "" {
		return errors.NewValidationError("params.message", "message must contain non-empty text")
	}
	message.TaskId = strings.TrimSpace(message.TaskId)
	message.MessageId = strings.TrimSpace(message.MessageId)
	message.ContextId = strings.TrimSpace(message.ContextId)
	if utf8.RuneCountInString(message.ContextId) > interfaces.ConversationKeyMaxLength {
		return errors.NewValidationError(
			"params.message.contextId",
			"contextId must be at most "+strconv.Itoa(interfaces.ConversationKeyMaxLength)+" characters",
		)
	}
	return nil
}

// ReturnsImmediately asks for a task instead of the answer.
func (r *HandleA2AMessageRequest) ReturnsImmediately() bool {
	return r.Params.Configuration != nil && r.Params.Configuration.ReturnImmediately
}

// ValidateTaskId checks params.id for GetTask and CancelTask.
func (r *HandleA2AMessageRequest) ValidateTaskId() error {
	r.Params.Id = strings.TrimSpace(r.Params.Id)
	if r.Params.Id == "" {
		return errors.NewValidationError("params.id", "the task id is required")
	}
	return nil
}

// ToA2ATaskFilter pages ownerId's tasks, reading pageToken as the page number a previous nextPageToken handed out.
func (r *HandleA2AMessageRequest) ToA2ATaskFilter(ownerId string) (*interfaces.A2ATaskFilter, error) {
	params := &r.Params
	filter := &interfaces.A2ATaskFilter{OwnerId: ownerId, Limit: defaultListTasksPageSize}
	if params.PageSize != nil && *params.PageSize > 0 {
		filter.Limit = min(*params.PageSize, maxListTasksPageSize)
	}
	if token := strings.TrimSpace(params.PageToken); token != "" {
		page, err := strconv.Atoi(token)
		if err != nil || page < 1 || page > math.MaxInt32/filter.Limit {
			return nil, errors.NewValidationError("params.pageToken", "is not a page token this agent issued")
		}
		filter.Offset = (page - 1) * filter.Limit
	}
	if contextId := strings.TrimSpace(params.ContextId); contextId != "" {
		filter.ConversationId = &contextId
	}
	if status := strings.TrimSpace(params.Status); status != "" && status != a2a.TaskStateUnspecified {
		state, known := r.a2aTaskState(status)
		if !known {
			return nil, errors.NewValidationError("params.status", "must be a TASK_STATE_ value")
		}
		filter.State = &state
	}
	if after := strings.TrimSpace(params.StatusTimestampAfter); after != "" {
		timestamp, err := time.Parse(time.RFC3339, after)
		if err != nil {
			return nil, errors.NewValidationError("params.statusTimestampAfter", "must be an ISO 8601 timestamp")
		}
		filter.UpdatedAfter = &timestamp
	}
	return filter, nil
}

// a2aTaskState maps an A2A task state; false for one A2A does not define.
func (r *HandleA2AMessageRequest) a2aTaskState(status string) (interfaces.A2ATaskState, bool) {
	switch status {
	case a2a.TaskStateSubmitted:
		return interfaces.A2ATaskStateSubmitted, true
	case a2a.TaskStateWorking:
		return interfaces.A2ATaskStateWorking, true
	case a2a.TaskStateCompleted:
		return interfaces.A2ATaskStateCompleted, true
	case a2a.TaskStateFailed:
		return interfaces.A2ATaskStateFailed, true
	case a2a.TaskStateCanceled:
		return interfaces.A2ATaskStateCanceled, true
	case a2a.TaskStateInputRequired, a2a.TaskStateRejected, a2a.TaskStateAuthRequired:
		// A valid state no A2A task takes: it matches no task.
		return interfaces.A2ATaskState(strings.ToLower(strings.TrimPrefix(status, "TASK_STATE_"))), true
	default:
		return "", false
	}
}

// ToA2ATask keeps the message and its verified payment, to drive and settle in the background.
func (r *HandleA2AMessageRequest) ToA2ATask(id string, ownerId string, conversationId string) *interfaces.A2ATask {
	return &interfaces.A2ATask{
		Id:             id,
		OwnerId:        ownerId,
		ConversationId: conversationId,
		State:          interfaces.A2ATaskStateSubmitted,
		Input: interfaces.A2ATaskInput{
			Inputs:  []interfaces.A2ATaskMessage{{Role: "user", Content: strings.TrimSpace(r.Params.Message.Text())}},
			Payment: r.Payment.ToA2ATaskPayment(),
		},
	}
}

// ToTurn keys the turn on contextId.
func (r *HandleA2AMessageRequest) ToTurn() *interfaces.ResponseTurn {
	message := r.Params.Message
	return &interfaces.ResponseTurn{
		ConversationKey: message.ContextId,
		Inputs:          []interfaces.ResponseTurnInput{{Role: "user", Content: strings.TrimSpace(message.Text())}},
		Payment:         r.Payment.ToPayment(),
	}
}
