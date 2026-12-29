package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/requests"
)

type DeleteAccessGrant struct {
	accessClient interfaces.AccessClientInterface
}

func NewDeleteAccessGrant(accessClient interfaces.AccessClientInterface) *DeleteAccessGrant {
	return &DeleteAccessGrant{accessClient: accessClient}
}

func (u *DeleteAccessGrant) Execute(ctx context.Context, request *requests.DeleteAccessGrantRequest) error {
	if err := helpers.RequirePermission(ctx, access.ScopeAccess, access.LevelWrite); err != nil {
		return err
	}
	return u.accessClient.DeleteGrant(ctx, request.Id)
}
