package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/responses"
)

type UpdateAccessGrant struct {
	accessClient interfaces.AccessClientInterface
}

func NewUpdateAccessGrant(accessClient interfaces.AccessClientInterface) *UpdateAccessGrant {
	return &UpdateAccessGrant{accessClient: accessClient}
}

func (u *UpdateAccessGrant) Execute(
	ctx context.Context,
	request *requests.UpdateAccessGrantRequest,
) (*responses.AccessGrantResponse, error) {
	if err := helpers.RequirePermission(ctx, access.ScopeAccess, access.LevelWrite); err != nil {
		return nil, err
	}

	payload, err := u.accessClient.UpdateGrant(ctx, request.Id, request.ToExternal())
	if err != nil {
		return nil, err
	}
	return responses.ToAccessGrantResponse(payload), nil
}
