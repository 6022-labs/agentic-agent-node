package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

type ListAccessGrants struct {
	accessGrantRepository repositories.AccessGrantRepositoryInterface
}

func NewListAccessGrants(accessGrantRepository repositories.AccessGrantRepositoryInterface) *ListAccessGrants {
	return &ListAccessGrants{accessGrantRepository: accessGrantRepository}
}

func (u *ListAccessGrants) Execute(ctx context.Context) (*responses.ListAccessGrantsResponse, error) {
	grants, err := u.accessGrantRepository.List(ctx)
	if err != nil {
		return nil, errors.NewInternalError("list_failed", err)
	}
	out := make([]responses.AccessGrantResponse, len(grants))
	for i := range grants {
		out[i].FromModel(&grants[i])
	}
	return &responses.ListAccessGrantsResponse{Grants: out}, nil
}
