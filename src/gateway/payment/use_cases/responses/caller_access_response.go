package responses

import "github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"

// CallerAccessResponse is the runtime's verdict on a gated request.
type CallerAccessResponse struct {
	*models.ExternalPaymentReceiveAccessDecision
}
