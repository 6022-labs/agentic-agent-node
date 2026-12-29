package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/responses"
)

// GetMyAccess needs no permission: it only tells callers what they already hold.
type GetMyAccess struct{}

func NewGetMyAccess() *GetMyAccess {
	return &GetMyAccess{}
}

func (u *GetMyAccess) Execute(ctx context.Context) (*responses.MyAccessResponse, error) {
	caller, ok := helpers.CallerFromContext(ctx)
	if !ok {
		return nil, errors.NewUnauthorizedError("missing_caller_id", "an authenticated caller is required")
	}
	return responses.ToMyAccessResponse(caller), nil
}
