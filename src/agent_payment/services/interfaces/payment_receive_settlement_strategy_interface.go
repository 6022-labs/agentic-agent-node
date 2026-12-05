package interfaces

import (
	"context"
	"encoding/json"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
)

// PaymentReceivePayment is a payment an access decision matched, opaque outside its method's strategy.
type PaymentReceivePayment struct {
	Method       enums.PaymentMethod
	Payload      json.RawMessage
	Requirements json.RawMessage
}

type PaymentReceiveSettlementStrategyInterface interface {
	Method() enums.PaymentMethod
	// Verify checks the payment can settle; a refusal is a PaymentRequiredError naming why,
	// an unreachable settler an UnavailableError.
	Verify(ctx context.Context, payment *PaymentReceivePayment) error
	// SettleBy is when the work the payment buys must end for its settlement to still succeed.
	SettleBy(payment *PaymentReceivePayment) (time.Time, error)
	// Settle collects the payment and returns the method's receipt;
	// any failure is a PaymentRequiredError settlement_failed, as the caller was not charged.
	Settle(ctx context.Context, payment *PaymentReceivePayment) (json.RawMessage, error)
}
