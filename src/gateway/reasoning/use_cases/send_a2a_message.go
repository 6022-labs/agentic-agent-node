package use_cases

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/responses"
)

type SendA2AMessageInterface interface {
	// Execute answers one A2A JSON-RPC call: SendMessage runs a Responses turn, other methods answer per capabilities.
	// Protocol failures are *errors.JsonRpcError; the rest are domain errors for the JSON-RPC error mapping.
	Execute(ctx context.Context, request *requests.A2ARequest) (*responses.A2AResponse, error)
}

type SendA2AMessage struct {
	createResponse CreateResponseInterface
}

func NewSendA2AMessage(createResponse CreateResponseInterface) *SendA2AMessage {
	return &SendA2AMessage{createResponse: createResponse}
}

// ListTasks page sizes, per A2A: 50 when unset, at most 100.
const (
	defaultListTasksPageSize = 50
	maxListTasksPageSize     = 100
)

func (u *SendA2AMessage) Execute(ctx context.Context, request *requests.A2ARequest) (*responses.A2AResponse, error) {
	if err := request.ValidateEnvelope(); err != nil {
		return nil, err
	}
	switch {
	case request.Method == requests.A2AMethodSendMessage:
		return u.sendMessage(ctx, request)
	case request.Method == requests.A2AMethodListTasks:
		return u.listTasks(request), nil
	case request.Method == requests.A2AMethodGetTask || request.Method == requests.A2AMethodCancelTask:
		// Every turn answers with a message, so no task ever exists.
		return nil, errors.NewJsonRpcError(
			requests.A2ATaskNotFound,
			requests.A2AErrorDomain,
			"TASK_NOT_FOUND",
			"task not found",
		)
	case request.Method.IsStreaming():
		return nil, errors.NewJsonRpcError(
			requests.A2AUnsupportedOperation,
			requests.A2AErrorDomain,
			"UNSUPPORTED_OPERATION",
			"streaming is not supported",
		)
	case request.Method.IsPushNotificationConfig():
		return nil, errors.NewJsonRpcError(
			requests.A2APushNotificationNotSupported, requests.A2AErrorDomain,
			"PUSH_NOTIFICATION_NOT_SUPPORTED",
			"push notifications are not supported",
		)
	case request.Method == requests.A2AMethodGetExtendedAgentCard:
		return nil, errors.NewJsonRpcError(
			requests.A2AUnsupportedOperation,
			requests.A2AErrorDomain,
			"UNSUPPORTED_OPERATION",
			"there is no extended agent card",
		)
	default:
		return nil, errors.NewJsonRpcError(
			errors.JsonRpcMethodNotFound,
			requests.A2AErrorDomain,
			"METHOD_NOT_FOUND",
			"method not found: "+request.Method.String(),
		)
	}
}

func (u *SendA2AMessage) listTasks(request *requests.A2ARequest) *responses.A2AResponse {
	pageSize := defaultListTasksPageSize
	if request.Params.PageSize != nil && *request.Params.PageSize > 0 {
		pageSize = min(*request.Params.PageSize, maxListTasksPageSize)
	}
	return &responses.A2AResponse{
		JsonRpc: "2.0",
		Id:      request.Id,
		Result:  &responses.ListTasksResult{Tasks: []any{}, PageSize: pageSize},
	}
}

func (u *SendA2AMessage) sendMessage(
	ctx context.Context,
	request *requests.A2ARequest,
) (*responses.A2AResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	text := strings.TrimSpace(request.Params.Message.Text())
	createRequest := &requests.CreateResponseRequest{
		Input: requests.ResponseInput{
			Messages: []requests.InputMessage{{
				Role:    "user",
				Content: text,
			}},
		},
		Payment: request.Payment,
	}
	contextId := request.Params.Message.ContextId
	if contextId != "" {
		createRequest.Conversation = &requests.ConversationRef{
			Id: contextId,
		}
	}

	result, err := u.createResponse.Execute(ctx, createRequest)
	if err != nil {
		return nil, err
	}

	return &responses.A2AResponse{
		JsonRpc:        "2.0",
		Id:             request.Id,
		Billable:       true,
		PaymentReceipt: result.PaymentReceipt,
		Result: &responses.SendMessageResult{
			Message: &responses.A2AMessage{
				MessageId: uuid.NewString(),
				Role:      a2aRoleAgent,
				Parts:     []responses.A2APart{{Text: u.assistantText(result)}},
				ContextId: u.responseContextId(result, contextId),
			},
		},
	}, nil
}

const a2aRoleAgent = "ROLE_AGENT"

func (u *SendA2AMessage) assistantText(result *responses.Response) string {
	var builder strings.Builder
	for _, item := range result.Output {
		if item.Role != "" && item.Role != "assistant" {
			continue
		}
		for _, content := range item.Content {
			switch content.Type {
			case "", "text", "output_text":
				builder.WriteString(content.Text)
			}
		}
	}
	return builder.String()
}

func (u *SendA2AMessage) responseContextId(result *responses.Response, fallback string) string {
	if result.Conversation != nil && strings.TrimSpace(result.Conversation.Id) != "" {
		return result.Conversation.Id
	}
	return fallback
}
