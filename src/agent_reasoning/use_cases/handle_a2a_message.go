package use_cases

import (
	"context"
	goerrors "errors"
	"fmt"

	knowledge_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_knowledge/services/interfaces"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/google/uuid"
)

type HandleA2AMessageInterface interface {
	// Execute answers one A2A JSON-RPC call; protocol failures are *errors.JsonRpcError.
	Execute(ctx context.Context, request *requests.HandleA2AMessageRequest) (*responses.HandleA2AMessageResponse, error)
}

type HandleA2AMessage struct {
	responseDriver       interfaces.ResponseDriverInterface
	a2aTaskResolver      interfaces.A2ATaskResolverInterface
	conversationResolver knowledge_interfaces.ConversationResolverInterface
}

func NewHandleA2AMessage(
	responseDriver interfaces.ResponseDriverInterface,
	a2aTaskResolver interfaces.A2ATaskResolverInterface,
	conversationResolver knowledge_interfaces.ConversationResolverInterface,
) *HandleA2AMessage {
	return &HandleA2AMessage{
		responseDriver:       responseDriver,
		a2aTaskResolver:      a2aTaskResolver,
		conversationResolver: conversationResolver,
	}
}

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
		return u.listTasks(ctx, request)
	case request.Method == a2a.MethodGetTask:
		return u.getTask(ctx, request)
	case request.Method == a2a.MethodCancelTask:
		return u.cancelTask(ctx, request)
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

func (u *HandleA2AMessage) sendMessage(
	ctx context.Context,
	request *requests.HandleA2AMessageRequest,
) (*responses.HandleA2AMessageResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	if request.Params.Message.TaskId != "" {
		return nil, u.followUpError(ctx, request.Params.Message.TaskId)
	}
	if request.ReturnsImmediately() {
		return u.submitTask(ctx, request)
	}

	result, err := u.responseDriver.Drive(helpers.WithA2ATurn(ctx), request.ToTurn())
	if err != nil {
		return nil, err
	}

	response := &responses.HandleA2AMessageResponse{}
	response.FromTurn(request, result)
	return response, nil
}

// submitTask creates the task once per caller and messageId; a resubmission returns it unchanged.
func (u *HandleA2AMessage) submitTask(
	ctx context.Context,
	request *requests.HandleA2AMessageRequest,
) (*responses.HandleA2AMessageResponse, error) {
	callerId, err := helpers.RequireCallerId(ctx)
	if err != nil {
		return nil, err
	}

	response := &responses.HandleA2AMessageResponse{}
	id := u.taskId(callerId, request.Params.Message.MessageId)
	task, err := u.a2aTaskResolver.Get(ctx, id, callerId)
	if err != nil {
		return nil, errors.NewInternalError("a2a_task_submit_failed", err)
	}
	if task != nil {
		response.FromSubmittedTask(request, task, false)
		return response, nil
	}

	// An empty contextId gets a random conversation id: one derived from the task id could be claimed first.
	conversationId, err := u.conversationResolver.Resolve(ctx, request.Params.Message.ContextId, callerId)
	if err != nil {
		return nil, u.resolveError(err)
	}
	task, created, err := u.a2aTaskResolver.CreateOnce(ctx, request.ToA2ATask(id, callerId, conversationId))
	if err != nil {
		return nil, errors.NewInternalError("a2a_task_submit_failed", err)
	}
	// A concurrent resubmission may have won: only one call serves the task.
	response.FromSubmittedTask(request, task, created)
	return response, nil
}

func (u *HandleA2AMessage) getTask(
	ctx context.Context,
	request *requests.HandleA2AMessageRequest,
) (*responses.HandleA2AMessageResponse, error) {
	if err := request.ValidateTaskId(); err != nil {
		return nil, err
	}
	task, err := u.ownedTask(ctx, request.Params.Id)
	if err != nil {
		return nil, err
	}

	response := &responses.HandleA2AMessageResponse{}
	response.FromTask(request, task)
	return response, nil
}

// cancelTask cancels a submitted task and asks a working one to stop.
func (u *HandleA2AMessage) cancelTask(
	ctx context.Context,
	request *requests.HandleA2AMessageRequest,
) (*responses.HandleA2AMessageResponse, error) {
	if err := request.ValidateTaskId(); err != nil {
		return nil, err
	}
	callerId, err := helpers.RequireCallerId(ctx)
	if err != nil {
		return nil, err
	}
	task, err := u.ownedTask(ctx, request.Params.Id)
	if err != nil {
		return nil, err
	}
	if task.FinishedAt != nil {
		return nil, u.notCancelableError()
	}

	canceled, err := u.a2aTaskResolver.RequestCancel(ctx, task.Id, callerId)
	if err != nil {
		return nil, errors.NewInternalError("a2a_task_cancel_failed", err)
	}
	if !canceled {
		return nil, u.notCancelableError()
	}
	task, err = u.ownedTask(ctx, task.Id)
	if err != nil {
		return nil, err
	}

	response := &responses.HandleA2AMessageResponse{}
	response.FromTask(request, task)
	return response, nil
}

func (u *HandleA2AMessage) listTasks(
	ctx context.Context,
	request *requests.HandleA2AMessageRequest,
) (*responses.HandleA2AMessageResponse, error) {
	callerId, err := helpers.RequireCallerId(ctx)
	if err != nil {
		return nil, err
	}
	filter, err := request.ToA2ATaskFilter(callerId)
	if err != nil {
		return nil, err
	}
	tasks, total, err := u.a2aTaskResolver.List(ctx, filter)
	if err != nil {
		return nil, errors.NewInternalError("a2a_task_list_failed", err)
	}

	response := &responses.HandleA2AMessageResponse{}
	response.FromTaskPage(request, filter, tasks, total)
	return response, nil
}

// followUpError refuses a message to a task: tasks never wait for input.
func (u *HandleA2AMessage) followUpError(ctx context.Context, taskId string) error {
	if _, err := u.ownedTask(ctx, taskId); err != nil {
		return err
	}
	return errors.NewJsonRpcError(
		a2a.UnsupportedOperation, a2a.ErrorDomain,
		"UNSUPPORTED_OPERATION",
		"a task takes no follow-up message; send a new message with its contextId",
	)
}

// ownedTask reads another caller's task as not found.
func (u *HandleA2AMessage) ownedTask(ctx context.Context, id string) (*interfaces.A2ATask, error) {
	callerId, err := helpers.RequireCallerId(ctx)
	if err != nil {
		return nil, err
	}
	task, err := u.a2aTaskResolver.Get(ctx, id, callerId)
	if err != nil {
		return nil, errors.NewInternalError("a2a_task_lookup_failed", err)
	}
	if task == nil {
		return nil, errors.NewJsonRpcError(a2a.TaskNotFound, a2a.ErrorDomain, "TASK_NOT_FOUND", "task not found")
	}
	return task, nil
}

func (u *HandleA2AMessage) notCancelableError() error {
	return errors.NewJsonRpcError(
		a2a.TaskNotCancelable, a2a.ErrorDomain,
		"TASK_NOT_CANCELABLE",
		"the task already finished",
	)
}

// taskId is stable per caller and messageId; the length prefix keeps them apart.
func (u *HandleA2AMessage) taskId(callerId string, messageId string) string {
	name := fmt.Sprintf("a2a-task:%d:%s:%s", len(callerId), callerId, messageId)
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte(name)).String()
}

func (u *HandleA2AMessage) resolveError(err error) error {
	switch {
	case goerrors.Is(err, errors.ErrConversationUnavailable):
		return errors.NewConflictError("conversation_unavailable", err.Error())
	case goerrors.Is(err, errors.ErrAgentNotMinted):
		return errors.NewConflictError("agent_not_minted", err.Error())
	default:
		return errors.NewInternalError("a2a_task_submit_failed", err)
	}
}
