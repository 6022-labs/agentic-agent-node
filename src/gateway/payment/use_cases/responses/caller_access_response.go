package responses

import (
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
)

// CallerAccessResponse is the runtime's verdict plus the sign-in challenge a 402 offers.
type CallerAccessResponse struct {
	*models.ExternalPaymentReceiveAccessDecision

	// SignInWithX is set on a 402 when signing in could unlock a free price.
	SignInWithX *x402.SignInWithXChallenge
	// ResourceUrl is set on a 402: the route as callers reach it, not as the gateway behind nginx sees it.
	ResourceUrl string
}
