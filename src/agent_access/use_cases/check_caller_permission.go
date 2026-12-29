package use_cases

import (
	"context"
	"strings"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type CheckCallerPermissionInterface interface {
	// Execute answers for an already authenticated caller; one without a grant is simply not allowed.
	Execute(
		ctx context.Context,
		request *requests.CheckCallerPermissionRequest,
	) (*responses.CheckCallerPermissionResponse, error)
}

type CheckCallerPermission struct {
	accessGrantRepository repositories.AccessGrantRepositoryInterface
}

func NewCheckCallerPermission(
	accessGrantRepository repositories.AccessGrantRepositoryInterface,
) *CheckCallerPermission {
	return &CheckCallerPermission{accessGrantRepository: accessGrantRepository}
}

func (u *CheckCallerPermission) Execute(
	ctx context.Context,
	request *requests.CheckCallerPermissionRequest,
) (*responses.CheckCallerPermissionResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	grants, err := u.grantsOf(ctx, request.CallerId)
	if err != nil {
		return nil, errors.NewInternalError("access_lookup_failed", err)
	}
	now := time.Now()
	return &responses.CheckCallerPermissionResponse{
		Allowed: lo.SomeBy(grants, func(grant models.AccessGrant) bool {
			return !grant.IsExpired(now) && grant.EffectivePermissions().Allows(request.Scope, request.Level)
		}),
	}, nil
}

func (u *CheckCallerPermission) grantsOf(ctx context.Context, callerId string) ([]models.AccessGrant, error) {
	rawId, isApiKey := strings.CutPrefix(callerId, models.ApiKeyCallerIdPrefix)
	if !isApiKey {
		return u.accessGrantRepository.ListByAddress(ctx, callerId)
	}
	id, err := uuid.Parse(rawId)
	if err != nil {
		return nil, nil
	}
	grant, err := u.accessGrantRepository.GetById(ctx, id)
	if err != nil || grant == nil {
		return nil, err
	}
	return []models.AccessGrant{*grant}, nil
}
