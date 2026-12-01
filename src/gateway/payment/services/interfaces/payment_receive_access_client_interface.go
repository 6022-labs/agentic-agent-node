package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
)

// PaymentReceiveAccessClientInterface is the gateway-side port for the runtime's access decision.
type PaymentReceiveAccessClientInterface interface {
	// Authorize sends whichever credentials the caller presented; all may be empty.
	Authorize(
		ctx context.Context,
		credentials *models.ExternalPaymentReceiveAccessCredentials,
	) (*models.ExternalPaymentReceiveAccessDecision, error)
	// Release frees a nonce Authorize claimed, so the caller can retry a request that failed.
	Release(ctx context.Context, payer string, nonce string) error
}
