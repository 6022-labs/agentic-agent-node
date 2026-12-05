package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/common/x402"
)

// X402FacilitatorRequesterInterface calls an x402 v2 facilitator at the baseUrl configured for the payment's network.
type X402FacilitatorRequesterInterface interface {
	// Verify asks the facilitator whether the payment is valid and fundable.
	Verify(
		ctx context.Context,
		baseUrl string,
		payload *x402.PaymentPayload,
		requirements *x402.PaymentRequirements,
	) (*x402.VerifyResponse, error)
	// Settle blocks until the transaction lands.
	Settle(
		ctx context.Context,
		baseUrl string,
		payload *x402.PaymentPayload,
		requirements *x402.PaymentRequirements,
	) (*x402.SettleResponse, error)
}
