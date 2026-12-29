package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	runtime_common_repositories "github.com/6022-labs/agentic-agent-node/src/runtime_common/repositories"
	runtime_common_interfaces "github.com/6022-labs/agentic-agent-node/src/runtime_common/services/interfaces"
	"github.com/samber/lo"
)

type SyncSystemGrantInterface interface {
	// Execute moves the system grant to the address; the address that held it before loses it.
	Execute(ctx context.Context, request *requests.SyncSystemGrantRequest) error
}

type SyncSystemGrant struct {
	accessGrantRepository repositories.AccessGrantRepositoryInterface
	unitOfWorkFactory     runtime_common_interfaces.UnitOfWorkFactoryInterface
}

func NewSyncSystemGrant(
	accessGrantRepository repositories.AccessGrantRepositoryInterface,
	unitOfWorkFactory runtime_common_interfaces.UnitOfWorkFactoryInterface,
) *SyncSystemGrant {
	return &SyncSystemGrant{accessGrantRepository: accessGrantRepository, unitOfWorkFactory: unitOfWorkFactory}
}

func (u *SyncSystemGrant) Execute(ctx context.Context, request *requests.SyncSystemGrantRequest) error {
	if err := request.ValidateAndSanitize(); err != nil {
		return err
	}

	unitOfWork, err := u.unitOfWorkFactory.Start(ctx)
	if err != nil {
		return errors.NewInternalError("save_failed", err)
	}
	defer func() { _ = unitOfWork.Rollback() }()

	if err := u.save(unitOfWork.Context(), request); err != nil {
		return errors.NewInternalError("save_failed", err)
	}
	if err := unitOfWork.Commit(); err != nil {
		return errors.NewInternalError("save_failed", err)
	}
	return nil
}

func (u *SyncSystemGrant) save(ctx context.Context, request *requests.SyncSystemGrantRequest) error {
	grant, err := u.accessGrantRepository.GetByRole(ctx, request.Role, runtime_common_repositories.ToLock)
	if err != nil {
		return err
	}
	if grant != nil && lo.FromPtr(grant.Address) == request.Address {
		return nil
	}

	if grant == nil {
		_, err = u.accessGrantRepository.Create(ctx, &models.AccessGrant{
			AgentId:     request.AgentId,
			Kind:        enums.AccessGrantKindWallet,
			Role:        request.Role,
			Name:        u.nameOf(request.Role),
			Address:     &request.Address,
			Permissions: access.Permissions{},
		})
	} else {
		grant.Address = &request.Address
		_, err = u.accessGrantRepository.Update(ctx, grant)
	}
	if err != nil {
		return err
	}
	return u.dropReplacedGrants(ctx, request.Address)
}

// dropReplacedGrants removes the address's own grant, or it would keep access after losing the system role.
func (u *SyncSystemGrant) dropReplacedGrants(ctx context.Context, address string) error {
	grants, err := u.accessGrantRepository.ListByAddress(ctx, address)
	if err != nil {
		return err
	}
	for _, grant := range grants {
		if grant.Role.IsSystem() {
			continue
		}
		if err := u.accessGrantRepository.DeleteById(ctx, grant.Id); err != nil {
			return err
		}
	}
	return nil
}

func (u *SyncSystemGrant) nameOf(role enums.AccessGrantRole) string {
	if role == enums.AccessGrantRoleOwner {
		return "Owner"
	}
	return "Agent wallet"
}
