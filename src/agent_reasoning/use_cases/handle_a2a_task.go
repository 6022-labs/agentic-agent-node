package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
)

type HandleA2ATaskInterface interface {
	// Execute drives and settles the A2A task as its owner.
	Execute(ctx context.Context, request *requests.HandleA2ATaskRequest) (*responses.HandleA2ATaskResponse, error)
}

type HandleA2ATask struct {
	responseDriver interfaces.ResponseDriverInterface
}

func NewHandleA2ATask(responseDriver interfaces.ResponseDriverInterface) *HandleA2ATask {
	return &HandleA2ATask{responseDriver: responseDriver}
}

func (u *HandleA2ATask) Execute(
	ctx context.Context,
	request *requests.HandleA2ATaskRequest,
) (*responses.HandleA2ATaskResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	ctx = helpers.ContextWithCallerId(ctx, request.OwnerId)
	driven, err := u.responseDriver.Drive(helpers.WithA2ATurn(ctx), request.ToTurn())
	if err != nil {
		return nil, err
	}

	response := &responses.HandleA2ATaskResponse{}
	response.FromTurn(driven)
	return response, nil
}
