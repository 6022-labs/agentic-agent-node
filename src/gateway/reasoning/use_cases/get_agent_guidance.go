package use_cases

import (
	"context"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	access_helpers "github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"

	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/responses"
)

type GetAgentGuidance struct {
	agentGuidanceClient gateway_interfaces.AgentGuidanceClientInterface
}

func NewGetAgentGuidance(agentGuidanceClient gateway_interfaces.AgentGuidanceClientInterface) *GetAgentGuidance {
	return &GetAgentGuidance{agentGuidanceClient: agentGuidanceClient}
}

func (u *GetAgentGuidance) Execute(ctx context.Context) (*responses.AgentGuidanceResponse, error) {
	if err := access_helpers.RequirePermission(ctx, access.ScopeIdentity, access.LevelRead); err != nil {
		return nil, err
	}
	payload, err := u.agentGuidanceClient.Get(ctx)
	if err != nil {
		return nil, err
	}
	return &responses.AgentGuidanceResponse{Content: payload.Content}, nil
}
