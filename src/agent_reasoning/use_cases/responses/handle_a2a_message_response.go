package responses

import (
	"encoding/json"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	"github.com/google/uuid"
)

// HandleA2AMessageResponse is the /internal/a2a body: the JSON-RPC answer for the caller, and what the gateway bills.
type HandleA2AMessageResponse struct {
	// Response's Result is a SendMessageResult or a ListTasksResult; a failed call carries a JSON-RPC error instead.
	Response a2a.Response `json:"response"`
	// TurnServed is true only when the call ran an agent turn, the one call a payment may settle.
	TurnServed bool `json:"turnServed"`
	// PaymentReceipt is in its method's shape (x402: a SettleResponse); paid turns only.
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
