package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/responses"
)

type ListAccessGrants struct {
	accessClient interfaces.AccessClientInterface
}

func NewListAccessGrants(accessClient interfaces.AccessClientInterface) *ListAccessGrants {
	return &ListAccessGrants{accessClient: accessClient}
}

func (u *ListAccessGrants) Execute(ctx context.Context) (*responses.ListAccessGrantsResponse, error) {
	if err := helpers.RequirePermission(ctx, access.ScopeAccess, access.LevelRead); err != nil {
		return nil, err
	}

	payload, err := u.accessClient.ListGrants(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]responses.AccessGrantResponse, 0, len(payload.Grants))
	for i := range payload.Grants {
		out = append(out, *responses.ToAccessGrantResponse(&payload.Grants[i]))
	}
	return &responses.ListAccessGrantsResponse{Grants: out}, nil
}
