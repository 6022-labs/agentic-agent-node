package responses

import (
	"encoding/json"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
)

// HandleA2ATaskResponse's PaymentReceipt is empty for a free task.
type HandleA2ATaskResponse struct {
	Completed      bool
	Reply          string
	PaymentReceipt json.RawMessage
}

func (r *HandleA2ATaskResponse) FromTurn(result *interfaces.ResponseTurnResult) {
	r.Completed = result.Completed
	r.Reply = result.Reply
	r.PaymentReceipt = result.PaymentReceipt
}
