package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/common/x402"
)

// SignInWithXChallengerInterface issues the sign-in-with-x challenge a 402 offers.
type SignInWithXChallengerInterface interface {
	// Challenge binds a fresh nonce to the route's public URI and offers the agent's EVM chains.
	// It returns nil when no chain is configured.
	Challenge(ctx context.Context, routePath string) (*x402.SignInWithXChallenge, error)
}
