package use_cases

import (
	"context"
	"time"

	metrics_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_access/metrics/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

// GetCallerAccess returns what a proven wallet or an API key may do.
type GetCallerAccess struct {
	accessGrantRepository repositories.AccessGrantRepositoryInterface
	apiKeyGenerator       interfaces.ApiKeyGeneratorInterface
	accessMetrics         metrics_interfaces.AccessMetricsInterface
}

func NewGetCallerAccess(
	accessGrantRepository repositories.AccessGrantRepositoryInterface,
	apiKeyGenerator interfaces.ApiKeyGeneratorInterface,
	accessMetrics metrics_interfaces.AccessMetricsInterface,
) *GetCallerAccess {
	return &GetCallerAccess{
		accessGrantRepository: accessGrantRepository,
		apiKeyGenerator:       apiKeyGenerator,
		accessMetrics:         accessMetrics,
	}
}

func (u *GetCallerAccess) Execute(
	ctx context.Context,
	request *requests.GetCallerAccessRequest,
) (*responses.GetCallerAccessResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	response, err := u.accessOf(ctx, request)
	switch err.(type) {
	case nil:
		u.accessMetrics.RecordAccessGranted(ctx)
	case *errors.UnauthorizedError:
		u.accessMetrics.RecordAccessDenied(ctx)
	default:
		u.accessMetrics.RecordAccessFailed(ctx)
	}
	return response, err
}

func (u *GetCallerAccess) accessOf(
	ctx context.Context,
	request *requests.GetCallerAccessRequest,
) (*responses.GetCallerAccessResponse, error) {
	if request.ApiKey != "" {
		return u.accessOfApiKey(ctx, request.ApiKey)
	}
	return u.accessOfWallet(ctx, request.Address)
}

func (u *GetCallerAccess) accessOfApiKey(
	ctx context.Context,
	apiKey string,
) (*responses.GetCallerAccessResponse, error) {
	grant, err := u.accessGrantRepository.GetByKeyHash(ctx, u.apiKeyGenerator.Hash(apiKey))
	if err != nil {
		return nil, errors.NewInternalError("access_lookup_failed", err)
	}
	if grant == nil {
		return nil, errors.NewUnauthorizedError("invalid_api_key", "unknown or deleted API key")
	}
	if grant.IsExpired(time.Now()) {
		return nil, errors.NewUnauthorizedError("access_expired", "this API key has expired")
	}
	// Keys can only be created once the agent is minted.
	response := &responses.GetCallerAccessResponse{}
	response.FromModel(grant)
	return response, nil
}

func (u *GetCallerAccess) accessOfWallet(
	ctx context.Context,
	address string,
) (*responses.GetCallerAccessResponse, error) {
	owner, err := u.accessGrantRepository.GetByRole(ctx, enums.AccessGrantRoleOwner)
	if err != nil {
		return nil, errors.NewInternalError("access_lookup_failed", err)
	}
	if owner == nil {
		// No NFT yet: open access while unclaimed.
		return &responses.GetCallerAccessResponse{
			CallerId:    address,
			Kind:        enums.AccessGrantKindWallet.String(),
			Permissions: access.NewFullPermissions(),
		}, nil
	}

	grants, err := u.accessGrantRepository.ListByAddress(ctx, address)
	if err != nil {
		return nil, errors.NewInternalError("access_lookup_failed", err)
	}
	grant := u.strongest(grants)
	if grant == nil {
		return nil, errors.NewUnauthorizedError("not_authorized", "this wallet has no access to the agent")
	}
	if grant.IsExpired(time.Now()) {
		return nil, errors.NewUnauthorizedError("access_expired", "this wallet's access has expired")
	}
	response := &responses.GetCallerAccessResponse{}
	response.FromModel(grant)
	return response, nil
}

// strongest prefers a system grant.
func (u *GetCallerAccess) strongest(grants []models.AccessGrant) *models.AccessGrant {
	var strongest *models.AccessGrant
	for i := range grants {
		grant := &grants[i]
		if strongest == nil || (grant.Role.IsSystem() && !strongest.Role.IsSystem()) {
			strongest = grant
		}
	}
	return strongest
}
