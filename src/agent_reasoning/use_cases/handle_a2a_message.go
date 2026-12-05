package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

type HandleA2AMessageInterface interface {
	// Execute answers one A2A JSON-RPC call: SendMessage runs an agent turn, other methods answer per capabilities.
	// Protocol failures are *errors.JsonRpcError; the rest are domain errors for the JSON-RPC error mapping.
	Execute(ctx context.Context, request *requests.HandleA2AMessageRequest) (*responses.HandleA2AMessageResponse, error)
}

type HandleA2AMessage struct {
	responseDriver interfaces.ResponseDriverInterface
}

func NewHandleA2AMessage(responseDriver interfaces.ResponseDriverInterface) *HandleA2AMessage {
	return &HandleA2AMessage{responseDriver: responseDriver}
}

// ListTasks page sizes, per A2A: 50 when unset, at most 100.
const (
	defaultListTasksPageSize = 50
	maxListTasksPageSize     = 100
)

func (u *HandleA2AMessage) Execute(
	ctx context.Context,
	request *requests.HandleA2AMessageRequest,
) (*responses.HandleA2AMessageResponse, error) {
	if err := request.ValidateEnvelope(); err != nil {
		return nil, err
	}
	switch {
	case request.Method == a2a.MethodSendMessage:
		return u.sendMessage(ctx, request)
	case request.Method == a2a.MethodListTasks:
		return u.listTasks(request), nil
	case request.Method == a2a.MethodGetTask || request.Method == a2a.MethodCancelTask:
		// Every turn answers with a message, so no task ever exists.
		return nil, errors.NewJsonRpcError(a2a.TaskNotFound, a2a.ErrorDomain, "TASK_NOT_FOUND", "task not found")
	case request.Method.IsStreaming():
		return nil, errors.NewJsonRpcError(
			a2a.UnsupportedOperation,
			a2a.ErrorDomain,
			"UNSUPPORTED_OPERATION",
			"streaming is not supported",
		)
	case request.Method.IsPushNotificationConfig():
		return nil, errors.NewJsonRpcError(
			a2a.PushNotificationNotSupported, a2a.ErrorDomain,
			"PUSH_NOTIFICATION_NOT_SUPPORTED",
			"push notifications are not supported",
		)
	case request.Method == a2a.MethodGetExtendedAgentCard:
		return nil, errors.NewJsonRpcError(
			a2a.UnsupportedOperation,
			a2a.ErrorDomain,
			"UNSUPPORTED_OPERATION",
			"there is no extended agent card",
		)
	default:
		return nil, errors.NewJsonRpcError(
			errors.JsonRpcMethodNotFound,
			a2a.ErrorDomain,
			"METHOD_NOT_FOUND",
			"method not found: "+request.Method.String(),
		)
	}
}

func (u *HandleA2AMessage) listTasks(request *requests.HandleA2AMessageRequest) *responses.HandleA2AMessageResponse {
	pageSize := defaultListTasksPageSize
	if request.Params.PageSize != nil && *request.Params.PageSize > 0 {
		pageSize = min(*request.Params.PageSize, maxListTasksPageSize)
	}
	return &responses.HandleA2AMessageResponse{
		Response: a2a.Response{
			JsonRpc: "2.0",
			Id:      request.Id,
			Result:  &a2a.ListTasksResult{Tasks: []any{}, PageSize: pageSize},
		},
	}
}

func (u *HandleA2AMessage) sendMessage(
	ctx context.Context,
	request *requests.HandleA2AMessageRequest,
) (*responses.HandleA2AMessageResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	result, err := u.responseDriver.Drive(ctx, request.ToTurn())
	if err != nil {
		return nil, err
	}

	response := &responses.HandleA2AMessageResponse{}
	response.FromTurn(request, result)
	return response, nil
}
