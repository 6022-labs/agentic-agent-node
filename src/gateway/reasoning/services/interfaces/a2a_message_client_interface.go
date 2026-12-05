package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/models"
)

type A2AMessageClientInterface interface {
	// Send forwards one A2A JSON-RPC call to the runtime; a JSON-RPC error is a successful answer, not an error.
	Send(
		ctx context.Context,
		payload *models.ExternalA2AMessagePayload,
	) (*models.ExternalA2AMessageResultPayload, error)
}
