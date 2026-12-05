package requests

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	payment_models "github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	"github.com/samber/lo"
)

// A2AVersion is the only A2A protocol version served.
const A2AVersion = "1.0"

// A2ARequest is the JSON-RPC 2.0 envelope for an A2A v1.0 call; body fields carry header:"-" so no header sets them.
type A2ARequest struct {
	JsonRpc string               `json:"jsonrpc" header:"-"           query:"-"`
	Id      json.RawMessage      `json:"id"      header:"-"           query:"-"`
	Method  A2AMethod            `json:"method"  header:"-"           query:"-"`
	Params  A2AMessageSendParams `json:"params"  header:"-"           query:"-"`
	Version string               `json:"-"       header:"A2A-Version" query:"A2A-Version"`
	// Payment comes from the access gate, never from the request.
	Payment *payment_models.ExternalPaymentReceivePayment `json:"-" header:"-" query:"-"`
}

// A2AMessageSendParams holds the params this agent reads: message for SendMessage, pageSize for ListTasks.
type A2AMessageSendParams struct {
	Message  A2AMessage `json:"message"`
	PageSize *int       `json:"pageSize,omitempty"`
}

type A2AMessage struct {
	MessageId string    `json:"messageId"`
	Role      string    `json:"role"`
	Parts     []A2APart `json:"parts"`
	ContextId string    `json:"contextId,omitempty"`
	TaskId    string    `json:"taskId,omitempty"`
}

// A2APart is the ProtoJSON oneof; only text is served, the other variants are detected to refuse them.
type A2APart struct {
	Text string          `json:"text"`
	Raw  json.RawMessage `json:"raw,omitempty"  swaggertype:"string"`
	Url  string          `json:"url,omitempty"`
	Data json.RawMessage `json:"data,omitempty" swaggertype:"object"`
}

// isNonText is a raw, url or data part; a serializer writing unset oneof fields as null is still text.
func (p A2APart) isNonText() bool {
	set := func(value json.RawMessage) bool {
		trimmed := bytes.TrimSpace(value)
		return len(trimmed) != 0 && !bytes.Equal(trimmed, []byte("null"))
	}
	return set(p.Raw) || set(p.Data) || strings.TrimSpace(p.Url) != ""
}

// Text joins the text of every part.
func (m *A2AMessage) Text() string {
	var builder strings.Builder
	for _, part := range m.Parts {
		builder.WriteString(part.Text)
	}
	return builder.String()
}

// ValidateEnvelope checks what every method shares: JSON-RPC 2.0, an id, and a served A2A version.
func (r *A2ARequest) ValidateEnvelope() error {
	if r.JsonRpc != "2.0" {
		return errors.NewJsonRpcError(
			errors.JsonRpcInvalidRequest,
			A2AErrorDomain,
			"INVALID_REQUEST",
			`jsonrpc must be "2.0"`,
		)
	}
	if id := bytes.TrimSpace(r.Id); len(id) == 0 || bytes.Equal(id, []byte("null")) {
		return errors.NewJsonRpcError(errors.JsonRpcInvalidRequest, A2AErrorDomain, "INVALID_REQUEST", "id is required")
	}
	// The spec reads a missing A2A-Version as 0.3; a v1.0 method name says 1.0 well enough.
	version := strings.TrimSpace(r.Version)
	if (version != "" && version != A2AVersion) || r.Method.IsV03() {
		return errors.NewJsonRpcError(
			A2AVersionNotSupported, A2AErrorDomain,
			"VERSION_NOT_SUPPORTED",
			"only A2A "+A2AVersion+" is supported (method names like SendMessage)",
		)
	}
	return nil
}

// ValidateAndSanitize checks a SendMessage turn's message.
func (r *A2ARequest) ValidateAndSanitize() error {
	message := &r.Params.Message
	if lo.ContainsBy(message.Parts, func(part A2APart) bool { return part.isNonText() }) {
		return errors.NewJsonRpcError(
			A2AContentTypeNotSupported, A2AErrorDomain,
			"CONTENT_TYPE_NOT_SUPPORTED",
			"only text parts are supported",
		)
	}
	if strings.TrimSpace(message.MessageId) == "" {
		return errors.NewValidationError("params.message.messageId", "messageId is required")
	}
	// "user" is the A2A 0.3 spelling, still sent by older 6022 callers.
	if message.Role != "ROLE_USER" && message.Role != "user" {
		return errors.NewValidationError("params.message.role", "role must be ROLE_USER")
	}
	if strings.TrimSpace(message.Text()) == "" {
		return errors.NewValidationError("params.message", "message must contain non-empty text")
	}
	// This agent keeps no tasks, so any taskId names one that does not exist.
	if strings.TrimSpace(message.TaskId) != "" {
		return errors.NewJsonRpcError(A2ATaskNotFound, A2AErrorDomain, "TASK_NOT_FOUND", "task not found")
	}
	message.ContextId = strings.TrimSpace(message.ContextId)
	return nil
}
