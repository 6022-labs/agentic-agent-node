package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

type DeleteAccessGrant struct {
	*AbstractAccessGrantUseCase
}

func NewDeleteAccessGrant(accessGrantRepository repositories.AccessGrantRepositoryInterface) *DeleteAccessGrant {
	return &DeleteAccessGrant{AbstractAccessGrantUseCase: NewAbstractAccessGrantUseCase(accessGrantRepository)}
}

func (u *DeleteAccessGrant) Execute(ctx context.Context, request *requests.DeleteAccessGrantRequest) error {
	grant, err := u.getEditable(ctx, request.Id)
	if err != nil {
		return err
	}
	if err := u.accessGrantRepository.DeleteById(ctx, grant.Id); err != nil {
		return errors.NewInternalError("delete_failed", err)
	}
	return nil
}
