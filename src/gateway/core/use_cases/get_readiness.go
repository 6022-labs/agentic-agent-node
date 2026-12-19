package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/use_cases/responses"
)

// GetReadiness tells whether the node can serve: the gateway is up before the runtime it forwards to.
type GetReadiness struct {
	runtimeReadinessClient interfaces.RuntimeReadinessClientInterface
}

func NewGetReadiness(runtimeReadinessClient interfaces.RuntimeReadinessClientInterface) *GetReadiness {
	return &GetReadiness{runtimeReadinessClient: runtimeReadinessClient}
}

func (u *GetReadiness) Execute(ctx context.Context) (*responses.GetReadinessResponse, error) {
	if err := u.runtimeReadinessClient.Check(ctx); err != nil {
		return nil, err
	}
	return &responses.GetReadinessResponse{Status: "ready"}, nil
}
