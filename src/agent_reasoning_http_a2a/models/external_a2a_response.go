package models

import "github.com/6022-labs/agentic-agent-node/src/common/a2a"

// ExternalA2AResponse is the JSON-RPC reply to SendMessage; Error is set instead of Result on a protocol failure.
type ExternalA2AResponse struct {
	JsonRpc string                 `json:"jsonrpc"`
	Id      any                    `json:"id"`
	Result  *a2a.SendMessageResult `json:"result,omitempty"`
	Error   *ExternalA2AError      `json:"error,omitempty"`
}

type ExternalA2AError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Text joins the text of every part; a reply carrying no message is empty.
func (r *ExternalA2AResponse) Text() string {
	if r.Result == nil || r.Result.Message == nil {
		return ""
	}
	return r.Result.Message.Text()
}

// ContextId is the conversation the peer threaded the reply onto, if any.
func (r *ExternalA2AResponse) ContextId() string {
	if r.Result == nil || r.Result.Message == nil {
		return ""
	}
	return r.Result.Message.ContextId
}
