package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
)

// PaymentTokenClientInterface is the gateway-side port for the runtime's ERC-20 metadata read.
type PaymentTokenClientInterface interface {
	// Get reads the token at asset on the CAIP-2 network; the runtime validates both.
	Get(ctx context.Context, network string, asset string) (*models.ExternalPaymentTokenPayload, error)
}
