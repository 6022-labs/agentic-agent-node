package use_cases

import (
	"context"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

type UpdateAccessGrant struct {
	*AbstractAccessGrantUseCase
}

func NewUpdateAccessGrant(accessGrantRepository repositories.AccessGrantRepositoryInterface) *UpdateAccessGrant {
	return &UpdateAccessGrant{AbstractAccessGrantUseCase: NewAbstractAccessGrantUseCase(accessGrantRepository)}
}

func (u *UpdateAccessGrant) Execute(
	ctx context.Context,
	request *requests.UpdateAccessGrantRequest,
) (*responses.AccessGrantResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}
	grant, err := u.getEditable(ctx, request.Id)
	if err != nil {
		return nil, err
	}
	if grant.IsExpired(time.Now()) {
		return nil, errors.NewConflictError(
			"access_expired",
			"this access has expired; remove it and give a new one",
		)
	}

	grant.Name = request.Name
	grant.Permissions = request.Permissions
	updated, err := u.accessGrantRepository.Update(ctx, grant)
	if err != nil {
		return nil, errors.NewInternalError("update_failed", err)
	}
	response := &responses.AccessGrantResponse{}
	response.FromModel(updated)
	return response, nil
}
