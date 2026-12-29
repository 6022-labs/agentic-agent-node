package requests

import (
	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/google/uuid"
)

// SyncSystemGrantRequest says which address now holds a system role: the agent's owner or the agent itself.
type SyncSystemGrantRequest struct {
	AgentId uuid.UUID
	Role    enums.AccessGrantRole
	Address string
}

func (r *SyncSystemGrantRequest) ValidateAndSanitize() error {
	if !r.Role.IsSystem() {
		return errors.NewValidationError("role", "must be owner or agent")
	}
	r.Address = helpers.NormalizeCallerId(r.Address)
	if !helpers.IsEthAddress(r.Address) {
		return errors.NewValidationError("address", "must be a 0x-prefixed 20-byte hex address")
	}
	return nil
}
