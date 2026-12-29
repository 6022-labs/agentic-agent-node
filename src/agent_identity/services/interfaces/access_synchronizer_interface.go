package interfaces

import (
	"context"

	"github.com/google/uuid"
)

// AccessSynchronizerInterface keeps access in line with the agent's wallets; calls join the caller's unit of work.
type AccessSynchronizerInterface interface {
	SyncOwner(ctx context.Context, agentId uuid.UUID, address string) error
	SyncAgentWallet(ctx context.Context, agentId uuid.UUID, address string) error
}
