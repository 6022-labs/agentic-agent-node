package responses

import (
	"encoding/json"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
)

// AuthorizePaymentReceiveAccessResponse is the runtime's verdict; the gateway only executes it.
type AuthorizePaymentReceiveAccessResponse struct {
	Outcome enums.PaymentReceiveAccessOutcome `json:"outcome"`
	// Payer is empty when the outcome refuses.
	Payer string `json:"payer,omitempty"`
	// ErrorCode lands in the x402 body's `error` field.
	ErrorCode string `json:"errorCode,omitempty"`
	// Accepts carries public rules only; scoped ones would leak their patterns.
	Accepts []x402.PaymentRequirements `json:"accepts"`
	// Payment is set only when the outcome is payable.
	Payment *PaymentReceivePaymentResponse `json:"payment,omitempty"`
	// Nonce is the claimed signature nonce, for the gateway to release when the request fails.
	Nonce string `json:"nonce,omitempty"`
}

// PaymentReceivePaymentResponse is opaque to the gateway: only the payment's method reads it.
type PaymentReceivePaymentResponse struct {
	Method       enums.PaymentMethod `json:"method"`
	Payload      json.RawMessage     `json:"payload"      swaggertype:"object"`
	Requirements json.RawMessage     `json:"requirements" swaggertype:"object"`
}

func ToAuthorizePaymentReceiveAccessResponse(
	decision *payment_interfaces.PaymentReceiveAccessDecision,
) *AuthorizePaymentReceiveAccessResponse {
	response := &AuthorizePaymentReceiveAccessResponse{
		Outcome:   decision.Outcome,
		Payer:     decision.Payer,
		ErrorCode: decision.ErrorCode,
		Accepts:   decision.Accepts,
	}
	if decision.Nonce != nil {
		response.Nonce = decision.Nonce.Value
	}
	if decision.Payment != nil {
		response.Payment = &PaymentReceivePaymentResponse{
			Method:       decision.Payment.Method,
			Payload:      decision.Payment.Payload,
			Requirements: decision.Payment.Requirements,
		}
	}
	return response
}
