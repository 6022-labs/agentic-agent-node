package interfaces

import (
	"context"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
)

// PaymentReceiveAccessCredentials is whatever the caller presented; every field may be empty.
type PaymentReceiveAccessCredentials struct {
	// Address is a caller the gateway already proved; it buys free access only.
	Address          string
	AddressProof     *PaymentReceiveAddressProof
	PaymentSignature string
}

// PaymentReceiveAddressProof is set when Address was proven by a single-use proof, claimed once.
type PaymentReceiveAddressProof struct {
	Nonce     string
	ExpiresAt time.Time
}

// PaymentReceiveAccessDecision is the verdict plus what executing it needs.
type PaymentReceiveAccessDecision struct {
	Outcome   enums.PaymentReceiveAccessOutcome
	Payer     string
	ErrorCode string
	Accepts   []x402.PaymentRequirements
	// Payment is set only when the outcome is payable.
	Payment *PaymentReceivePayment
	// Nonce is set when a signature or an address proof granted access, so it can be spent once.
	Nonce *PaymentReceiveSignedNonce
}

// PaymentReceiveSignedNonce is a signature's or address proof's nonce and when it expires.
type PaymentReceiveSignedNonce struct {
	Value     string
	ExpiresAt time.Time
}

// X402PaymentReceivePolicyEvaluatorInterface decides whether a caller may reach a gated route.
type X402PaymentReceivePolicyEvaluatorInterface interface {
	// Evaluate returns the verdict plus what advertising a 402 or settling the payment needs.
	Evaluate(ctx context.Context, credentials *PaymentReceiveAccessCredentials) (*PaymentReceiveAccessDecision, error)
}
