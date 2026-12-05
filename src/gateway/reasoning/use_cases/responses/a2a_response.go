package responses

import "encoding/json"

// A2AResponse is the JSON-RPC 2.0 success envelope; Result is a SendMessageResult or a ListTasksResult.
type A2AResponse struct {
	JsonRpc string          `json:"jsonrpc"`
	Id      json.RawMessage `json:"id"`
	Result  any             `json:"result"`
	// Billable is true only for a served SendMessage turn, the one call x402 may settle.
	Billable bool `json:"-"`
	// PaymentReceipt goes out through the access gate (x402: PAYMENT-RESPONSE), never in the body.
	PaymentReceipt json.RawMessage `json:"-"`
}

// ListTasksResult is the ProtoJSON of ListTasksResponse; this agent keeps no tasks, so it is always empty.
type ListTasksResult struct {
	Tasks         []any  `json:"tasks"`
	NextPageToken string `json:"nextPageToken"`
	PageSize      int    `json:"pageSize"`
	TotalSize     int    `json:"totalSize"`
}

// SendMessageResult is the ProtoJSON of SendMessageResponse's oneof; we always return the message variant.
type SendMessageResult struct {
	Message *A2AMessage `json:"message,omitempty"`
}

type A2AMessage struct {
	MessageId string    `json:"messageId"`
	Role      string    `json:"role"`
	Parts     []A2APart `json:"parts"`
	ContextId string    `json:"contextId,omitempty"`
}

type A2APart struct {
	Text string `json:"text"`
}
