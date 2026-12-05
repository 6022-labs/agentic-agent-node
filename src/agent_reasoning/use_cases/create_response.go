package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/responses"
)

type CreateResponseInterface interface {
	// Execute runs one OpenAI Responses API turn in the caller's session; a paid turn answers once it settled.
	Execute(ctx context.Context, request *requests.CreateResponseRequest) (*responses.CreateResponseResponse, error)
}

type CreateResponse struct {
	responseDriver interfaces.ResponseDriverInterface
}

func NewCreateResponse(responseDriver interfaces.ResponseDriverInterface) *CreateResponse {
	return &CreateResponse{responseDriver: responseDriver}
}

func (u *CreateResponse) Execute(
	ctx context.Context,
	request *requests.CreateResponseRequest,
) (*responses.CreateResponseResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	result, err := u.responseDriver.Drive(ctx, request.ToTurn())
	if err != nil {
		return nil, err
	}

	response := &responses.CreateResponseResponse{}
	response.FromTurn(request, result)
	return response, nil
}
