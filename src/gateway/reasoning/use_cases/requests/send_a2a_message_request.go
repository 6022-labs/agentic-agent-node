package requests

import (
	"encoding/json"

	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	payment_models "github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
)

// SendA2AMessageRequest is a raw A2A call; Version binds the A2A-Version query, then header, so the header wins.
type SendA2AMessageRequest struct {
	Body    json.RawMessage `header:"-"           query:"-"`
	Version string          `header:"A2A-Version" query:"A2A-Version"`
	// Payment comes from the access gate, never from the request.
	Payment *payment_models.ExternalPaymentReceivePayment `header:"-" query:"-"`
}

// ValidateAndSanitize only checks the body is JSON: the runtime owns the rest of the protocol.
func (r *SendA2AMessageRequest) ValidateAndSanitize() error {
	if !json.Valid(r.Body) {
		return errors.NewBadRequestError("invalid_json", "the body is not valid JSON")
	}
	return nil
}

// JsonRpcId is the call's id for a JSON-RPC error the gateway writes itself, nil when the body is no envelope.
func (r *SendA2AMessageRequest) JsonRpcId() json.RawMessage {
	var envelope a2a.Request
	if json.Unmarshal(r.Body, &envelope) != nil {
		return nil
	}
	return envelope.Id
}
