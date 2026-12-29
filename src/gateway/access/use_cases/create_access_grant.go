package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/responses"
)

type CreateAccessGrant struct {
	accessClient interfaces.AccessClientInterface
}

func NewCreateAccessGrant(accessClient interfaces.AccessClientInterface) *CreateAccessGrant {
	return &CreateAccessGrant{accessClient: accessClient}
}

func (u *CreateAccessGrant) Execute(
	ctx context.Context,
	request *requests.CreateAccessGrantRequest,
) (*responses.CreateAccessGrantResponse, error) {
	if err := helpers.RequirePermission(ctx, access.ScopeAccess, access.LevelWrite); err != nil {
		return nil, err
	}

	payload, err := u.accessClient.CreateGrant(ctx, request.ToExternal())
	if err != nil {
		return nil, err
	}
	return &responses.CreateAccessGrantResponse{
		AccessGrantResponse: *responses.ToAccessGrantResponse(&payload.ExternalAccessGrantPayload),
		ApiKey:              payload.ApiKey,
	}, nil
}
