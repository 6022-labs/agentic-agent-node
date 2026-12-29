package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/repositories"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/google/uuid"
)

// AbstractAccessGrantUseCase is embedded by the use cases that change an existing grant.
type AbstractAccessGrantUseCase struct {
	accessGrantRepository repositories.AccessGrantRepositoryInterface
}

func NewAbstractAccessGrantUseCase(
	accessGrantRepository repositories.AccessGrantRepositoryInterface,
) *AbstractAccessGrantUseCase {
	return &AbstractAccessGrantUseCase{accessGrantRepository: accessGrantRepository}
}

// getEditable refuses system grants: the node keeps them itself.
func (u *AbstractAccessGrantUseCase) getEditable(ctx context.Context, id uuid.UUID) (*models.AccessGrant, error) {
	grant, err := u.accessGrantRepository.GetById(ctx, id)
	if err != nil {
		return nil, errors.NewInternalError("access_lookup_failed", err)
	}
	if grant == nil {
		return nil, errors.NewNotFoundError("access_grant_not_found", "access grant not found")
	}
	if grant.Role.IsSystem() {
		return nil, errors.NewConflictError(
			"system_grant",
			"the owner and agent wallets always have full access; transfer the NFT to change the owner",
		)
	}
	return grant, nil
}
