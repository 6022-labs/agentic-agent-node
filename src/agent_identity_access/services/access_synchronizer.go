package services

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	access_use_cases "github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	"github.com/google/uuid"
)

// AccessSynchronizer keeps the owner and agent grants on the wallets agent_identity reports.
type AccessSynchronizer struct {
	syncSystemGrant access_use_cases.SyncSystemGrantInterface
}

func NewAccessSynchronizer(syncSystemGrant access_use_cases.SyncSystemGrantInterface) *AccessSynchronizer {
	return &AccessSynchronizer{syncSystemGrant: syncSystemGrant}
}

func (s *AccessSynchronizer) SyncOwner(ctx context.Context, agentId uuid.UUID, address string) error {
	return s.sync(ctx, agentId, enums.AccessGrantRoleOwner, address)
}

func (s *AccessSynchronizer) SyncAgentWallet(ctx context.Context, agentId uuid.UUID, address string) error {
	return s.sync(ctx, agentId, enums.AccessGrantRoleAgent, address)
}

func (s *AccessSynchronizer) sync(
	ctx context.Context,
	agentId uuid.UUID,
	role enums.AccessGrantRole,
	address string,
) error {
	return s.syncSystemGrant.Execute(ctx, &requests.SyncSystemGrantRequest{
		AgentId: agentId,
		Role:    role,
		Address: address,
	})
}
