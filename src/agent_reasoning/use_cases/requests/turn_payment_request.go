package requests

import (
	"encoding/json"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

// TurnPaymentRequest is a verified payment the turn settles once it succeeds.
type TurnPaymentRequest struct {
	Method       enums.PaymentMethod `json:"method"`
	Payload      json.RawMessage     `json:"payload"      swaggertype:"object"`
	Requirements json.RawMessage     `json:"requirements" swaggertype:"object"`
}

func (p *TurnPaymentRequest) ValidateAndSanitize() error {
	if err := p.Method.Set(p.Method.String()); err != nil {
		return errors.NewValidationError(
			"payment.method",
			"must be one of: "+enums.GetAllPaymentMethods().String(),
		)
	}
	if len(p.Payload) == 0 {
		return errors.NewValidationError("payment.payload", "is required")
	}
	if len(p.Requirements) == 0 {
		return errors.NewValidationError("payment.requirements", "is required")
	}
	return nil
}

func (p *TurnPaymentRequest) ToPayment() *payment_interfaces.PaymentReceivePayment {
	if p == nil {
		return nil
	}
	return &payment_interfaces.PaymentReceivePayment{
		Method:       p.Method,
		Payload:      p.Payload,
		Requirements: p.Requirements,
	}
}

// ToA2ATaskPayment keeps the payment for a task to settle once done.
func (p *TurnPaymentRequest) ToA2ATaskPayment() *interfaces.A2ATaskPayment {
	if p == nil {
		return nil
	}
	return &interfaces.A2ATaskPayment{Method: p.Method, Payload: p.Payload, Requirements: p.Requirements}
}
