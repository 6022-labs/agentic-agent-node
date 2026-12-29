package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
)

type CreateAccessGrant struct {
	accessGrantRepository repositories.AccessGrantRepositoryInterface
	apiKeyGenerator       interfaces.ApiKeyGeneratorInterface
}

func NewCreateAccessGrant(
	accessGrantRepository repositories.AccessGrantRepositoryInterface,
	apiKeyGenerator interfaces.ApiKeyGeneratorInterface,
) *CreateAccessGrant {
	return &CreateAccessGrant{accessGrantRepository: accessGrantRepository, apiKeyGenerator: apiKeyGenerator}
}

func (u *CreateAccessGrant) Execute(
	ctx context.Context,
	request *requests.CreateAccessGrantRequest,
) (*responses.CreateAccessGrantResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}
	callerId, err := helpers.RequireCallerId(ctx)
	if err != nil {
		return nil, err
	}

	owner, err := u.accessGrantRepository.GetByRole(ctx, enums.AccessGrantRoleOwner)
	if err != nil {
		return nil, errors.NewInternalError("create_failed", err)
	}
	// Any wallet can sign in before mint, so a grant left then would outlive the claim.
	if owner == nil {
		return nil, errors.NewConflictError("agent_not_minted", "agent identity is not minted yet")
	}

	grant := &models.AccessGrant{
		AgentId:     owner.AgentId,
		Kind:        request.Kind,
		Role:        enums.AccessGrantRoleMember,
		Name:        request.Name,
		Permissions: request.Permissions,
		ExpiresAt:   request.ExpiresAt,
		CreatedBy:   &callerId,
	}
	response := &responses.CreateAccessGrantResponse{}
	if request.Kind == enums.AccessGrantKindApiKey {
		apiKey, err := u.apiKeyGenerator.Generate()
		if err != nil {
			return nil, errors.NewInternalError("create_failed", err)
		}
		grant.KeyHash = &apiKey.Hash
		grant.KeyPrefix = &apiKey.Prefix
		response.ApiKey = &apiKey.Key
	} else {
		existing, err := u.accessGrantRepository.ListByAddress(ctx, request.Address)
		if err != nil {
			return nil, errors.NewInternalError("create_failed", err)
		}
		if len(existing) > 0 {
			return nil, errors.NewConflictError("access_grant_exists", "this wallet is already on the access list")
		}
		grant.Address = &request.Address
	}

	created, err := u.accessGrantRepository.Create(ctx, grant)
	if err != nil {
		return nil, errors.NewInternalError("create_failed", err)
	}
	response.FromModel(created)
	return response, nil
}
