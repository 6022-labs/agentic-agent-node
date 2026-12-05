package models

import (
	"encoding/json"

	payment_models "github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
)

// ExternalA2AMessagePayload mirrors POST /internal/a2a: the call passed through untouched, the runtime owns A2A.
type ExternalA2AMessagePayload struct {
	Request json.RawMessage                               `json:"request"`
	Payment *payment_models.ExternalPaymentReceivePayment `json:"payment,omitempty"`
	Version string                                        `json:"-"`
}

type ExternalA2AMessageResultPayload struct {
	Response       json.RawMessage `json:"response"`
	TurnServed     bool            `json:"turnServed"`
	PaymentReceipt json.RawMessage `json:"paymentReceipt,omitempty"`
}
