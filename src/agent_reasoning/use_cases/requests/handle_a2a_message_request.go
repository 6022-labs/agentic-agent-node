package requests

import (
	"bytes"
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/samber/lo"
)

// HandleA2AMessageRequest is the /internal/a2a body: the caller's JSON-RPC call and the gateway's verified payment.
type HandleA2AMessageRequest struct {
	a2a.Request `json:"request"`

	// Payment is settled only by a SendMessage turn that succeeds.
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
	// This agent keeps no tasks, so any taskId names one that does not exist.
	if strings.TrimSpace(message.TaskId) != "" {
		return errors.NewJsonRpcError(a2a.TaskNotFound, a2a.ErrorDomain, "TASK_NOT_FOUND", "task not found")
	}
	message.ContextId = strings.TrimSpace(message.ContextId)
	return nil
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
