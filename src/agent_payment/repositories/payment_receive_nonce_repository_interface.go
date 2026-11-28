package repositories

import (
	"context"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models"
)

// PaymentReceiveNonceRepositoryInterface remembers the signature nonces a caller already used.
type PaymentReceiveNonceRepositoryInterface interface {
	// Claim inserts the nonce and reports false, without error, when the payer already claimed it.
	Claim(ctx context.Context, nonce *models.PaymentReceiveNonce) (bool, error)
	DeleteByPayerAndNonce(ctx context.Context, payer string, nonce string) error
	// DeleteExpired removes every nonce whose signature expired before cutoff.
	DeleteExpired(ctx context.Context, cutoff time.Time) error
}
