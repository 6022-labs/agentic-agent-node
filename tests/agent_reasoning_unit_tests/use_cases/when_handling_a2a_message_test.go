package use_cases_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	knowledge_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_knowledge_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_mocks/services_mocks/interfaces_mocks"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

const a2aCallerId = "0xcaller"

type WhenHandlingA2AMessageTestingSuite struct {
	sut *use_cases.HandleA2AMessage

	mockResponseDriver       *interfaces_mocks.MockResponseDriverInterface
	mockA2ATaskResolver      *interfaces_mocks.MockA2ATaskResolverInterface
	mockConversationResolver *knowledge_interfaces_mocks.MockConversationResolverInterface
}

func WhenHandlingA2AMessageBeforeEach(t *testing.T) *WhenHandlingA2AMessageTestingSuite {
	mockController := gomock.NewController(t)
	mockResponseDriver := interfaces_mocks.NewMockResponseDriverInterface(mockController)
	mockA2ATaskResolver := interfaces_mocks.NewMockA2ATaskResolverInterface(mockController)
	mockConversationResolver := knowledge_interfaces_mocks.NewMockConversationResolverInterface(mockController)

	return &WhenHandlingA2AMessageTestingSuite{
		sut: use_cases.NewHandleA2AMessage(
			mockResponseDriver,
			mockA2ATaskResolver,
			mockConversationResolver,
		),
		mockResponseDriver:       mockResponseDriver,
		mockA2ATaskResolver:      mockA2ATaskResolver,
		mockConversationResolver: mockConversationResolver,
	}
}

// returnImmediatelyRequest asks for a task answering text in contextId.
func returnImmediatelyRequest(text string, contextId string) *requests.HandleA2AMessageRequest {
	request := a2aTextRequest(a2a.MethodSendMessage, text)
	request.Params.Message.ContextId = contextId
	request.Params.Configuration = &a2a.SendMessageConfiguration{ReturnImmediately: true}
	return request
}

func a2aTextRequest(method a2a.Method, text string) *requests.HandleA2AMessageRequest {
	return &requests.HandleA2AMessageRequest{
		Request: a2a.Request{
			JsonRpc: "2.0",
			Id:      json.RawMessage(`1`),
			Method:  method,
			Params: a2a.Params{
				Message: a2a.Message{
					MessageId: "m-1",
					Role:      a2a.RoleUser,
					Parts:     []a2a.Part{{Text: text}},
				},
			},
		},
	}
}

func assertA2AJsonRpcCode(t *testing.T, err error, code int) {
	t.Helper()
	var rpcErr *apperrors.JsonRpcError
	if assert.ErrorAs(t, err, &rpcErr) {
		assert.Equal(t, code, rpcErr.Code)
	}
}

// followUpRequest is a SendMessage whose message names an existing task.
func followUpRequest(taskId string) *requests.HandleA2AMessageRequest {
	request := a2aTextRequest(a2a.MethodSendMessage, "more")
	request.Params.Message.TaskId = taskId
	return request
}

// a2aTaskRequest is a GetTask or CancelTask call for taskId.
func a2aTaskRequest(method a2a.Method, taskId string) *requests.HandleA2AMessageRequest {
	request := a2aTextRequest(method, "")
	request.Params.Id = taskId
	return request
}

func a2aTask(t *testing.T, resp *responses.HandleA2AMessageResponse) *a2a.Task {
	t.Helper()
	if !assert.NotNil(t, resp) {
		return &a2a.Task{}
	}
	task, ok := resp.Response.Result.(*a2a.Task)
	if !assert.True(t, ok) {
		return &a2a.Task{}
	}
	return task
}

func listTasksResult(t *testing.T, resp *responses.HandleA2AMessageResponse) *a2a.ListTasksResult {
	t.Helper()
	if !assert.NotNil(t, resp) {
		return &a2a.ListTasksResult{}
	}
	result, ok := resp.Response.Result.(*a2a.ListTasksResult)
	if !assert.True(t, ok) {
		return &a2a.ListTasksResult{}
	}
	return result
}

func TestWhenHandlingA2AMessage(t *testing.T) {
	t.Parallel()

	ctx := helpers.ContextWithCallerId(context.Background(), a2aCallerId)

	t.Run("Given an invalid envelope", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an invalid request error without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			request := a2aTextRequest(a2a.MethodSendMessage, "hi")
			request.JsonRpc = "1.0"

			_, err := suite.sut.Execute(ctx, request)

			assertA2AJsonRpcCode(t, err, apperrors.JsonRpcInvalidRequest)
		})
	})

	t.Run("Given an invalid message", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(ctx, a2aTextRequest(a2a.MethodSendMessage, "  "))

			var validationErr *apperrors.ValidationError
			if assert.ErrorAs(t, err, &validationErr) {
				assert.Equal(t, "params.message", validationErr.Field)
			}
		})
	})

	t.Run("Given a GetTask call without params.id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a ValidationError on params.id without looking the task up", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(ctx, a2aTaskRequest(a2a.MethodGetTask, "  "))

			var validationErr *apperrors.ValidationError
			if assert.ErrorAs(t, err, &validationErr) {
				assert.Equal(t, "params.id", validationErr.Field)
			}
		})
	})

	t.Run("Given a GetTask call for a task the caller does not own", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().Get(ctx, "task-1", a2aCallerId).Return(nil, nil)
		}

		t.Run("Should answer the JSON-RPC task not found error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, a2aTaskRequest(a2a.MethodGetTask, " task-1 "))

			assertA2AJsonRpcCode(t, err, a2a.TaskNotFound)
		})
	})

	t.Run("Given a GetTask call whose lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().Get(ctx, "task-1", a2aCallerId).Return(nil, errors.New("db blew"))
		}

		t.Run("Should return an InternalError a2a_task_lookup_failed carrying the cause", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, a2aTaskRequest(a2a.MethodGetTask, "task-1"))

			var internalErr *apperrors.InternalError
			if assert.ErrorAs(t, err, &internalErr) {
				assert.Equal(t, "a2a_task_lookup_failed", internalErr.Code)
				assert.ErrorContains(t, internalErr.Cause, "db blew")
			}
		})
	})

	t.Run("Given a GetTask call without a caller id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Unauthorized without looking the task up", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(context.Background(), a2aTaskRequest(a2a.MethodGetTask, "task-1"))

			var unauthorizedErr *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
		})
	})

	t.Run("Given a GetTask call for the caller's working task", func(t *testing.T) {
		t.Parallel()

		task := &interfaces.A2ATask{Id: "task-1", State: interfaces.A2ATaskStateWorking, ConversationId: "ctx-1"}

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().Get(ctx, "task-1", a2aCallerId).Return(task, nil)
		}

		t.Run("Should answer the task in its working state, serving no turn", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(ctx, a2aTaskRequest(a2a.MethodGetTask, "task-1"))

			assert.NoError(t, err)
			got := a2aTask(t, resp)
			assert.Equal(t, "task-1", got.Id)
			assert.Equal(t, "ctx-1", got.ContextId)
			assert.Equal(t, a2a.TaskStateWorking, got.Status.State)
			assert.False(t, resp.TurnServed)
		})
	})

	t.Run("Given a CancelTask call without params.id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a ValidationError on params.id without looking the task up", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(ctx, a2aTaskRequest(a2a.MethodCancelTask, ""))

			var validationErr *apperrors.ValidationError
			if assert.ErrorAs(t, err, &validationErr) {
				assert.Equal(t, "params.id", validationErr.Field)
			}
		})
	})

	t.Run("Given a CancelTask call for a task the caller does not own", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().Get(ctx, "task-1", a2aCallerId).Return(nil, nil)
		}

		t.Run("Should answer the JSON-RPC task not found error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, a2aTaskRequest(a2a.MethodCancelTask, "task-1"))

			assertA2AJsonRpcCode(t, err, a2a.TaskNotFound)
		})
	})

	t.Run("Given a CancelTask call for a finished task", func(t *testing.T) {
		t.Parallel()

		finished := &interfaces.A2ATask{
			Id:         "task-1",
			State:      interfaces.A2ATaskStateCompleted,
			FinishedAt: lo.ToPtr(time.Now()),
		}

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().Get(ctx, "task-1", a2aCallerId).Return(finished, nil)
		}

		t.Run("Should answer the JSON-RPC task not cancelable error without requesting the cancel", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, a2aTaskRequest(a2a.MethodCancelTask, "task-1"))

			assertA2AJsonRpcCode(t, err, a2a.TaskNotCancelable)
		})
	})

	t.Run("Given a CancelTask call whose cancel request fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().
				Get(ctx, "task-1", a2aCallerId).
				Return(&interfaces.A2ATask{Id: "task-1"}, nil)
			suite.mockA2ATaskResolver.EXPECT().
				RequestCancel(ctx, "task-1", a2aCallerId).
				Return(false, errors.New("db blew"))
		}

		t.Run("Should return an InternalError a2a_task_cancel_failed carrying the cause", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, a2aTaskRequest(a2a.MethodCancelTask, "task-1"))

			var internalErr *apperrors.InternalError
			if assert.ErrorAs(t, err, &internalErr) {
				assert.Equal(t, "a2a_task_cancel_failed", internalErr.Code)
				assert.ErrorContains(t, internalErr.Cause, "db blew")
			}
		})
	})

	t.Run("Given a CancelTask call for a task that finishes before the cancel lands", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().
				Get(ctx, "task-1", a2aCallerId).
				Return(&interfaces.A2ATask{Id: "task-1"}, nil)
			suite.mockA2ATaskResolver.EXPECT().RequestCancel(ctx, "task-1", a2aCallerId).Return(false, nil)
		}

		t.Run("Should answer the JSON-RPC task not cancelable error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, a2aTaskRequest(a2a.MethodCancelTask, "task-1"))

			assertA2AJsonRpcCode(t, err, a2a.TaskNotCancelable)
		})
	})

	t.Run("Given a CancelTask call whose re-read fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			gomock.InOrder(
				suite.mockA2ATaskResolver.EXPECT().
					Get(ctx, "task-1", a2aCallerId).
					Return(&interfaces.A2ATask{Id: "task-1"}, nil),
				suite.mockA2ATaskResolver.EXPECT().RequestCancel(ctx, "task-1", a2aCallerId).Return(true, nil),
				suite.mockA2ATaskResolver.EXPECT().Get(ctx, "task-1", a2aCallerId).Return(nil, errors.New("db blew")),
			)
		}

		t.Run("Should return an InternalError a2a_task_lookup_failed", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, a2aTaskRequest(a2a.MethodCancelTask, "task-1"))

			var internalErr *apperrors.InternalError
			if assert.ErrorAs(t, err, &internalErr) {
				assert.Equal(t, "a2a_task_lookup_failed", internalErr.Code)
			}
		})
	})

	t.Run("Given a CancelTask call for the caller's submitted task", func(t *testing.T) {
		t.Parallel()

		canceled := &interfaces.A2ATask{Id: "task-1", State: interfaces.A2ATaskStateCanceled, ConversationId: "ctx-1"}

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			gomock.InOrder(
				suite.mockA2ATaskResolver.EXPECT().
					Get(ctx, "task-1", a2aCallerId).
					Return(&interfaces.A2ATask{Id: "task-1"}, nil),
				suite.mockA2ATaskResolver.EXPECT().RequestCancel(ctx, "task-1", a2aCallerId).Return(true, nil),
				suite.mockA2ATaskResolver.EXPECT().Get(ctx, "task-1", a2aCallerId).Return(canceled, nil),
			)
		}

		t.Run("Should request the cancel and answer the task re-read in the canceled state", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(ctx, a2aTaskRequest(a2a.MethodCancelTask, "task-1"))

			assert.NoError(t, err)
			assert.Equal(t, a2a.TaskStateCanceled, a2aTask(t, resp).Status.State)
		})
	})

	t.Run("Given a ListTasks call with an unreadable pageToken", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a ValidationError on params.pageToken without listing", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			request := a2aTextRequest(a2a.MethodListTasks, "")
			request.Params.PageToken = "not-a-page"

			_, err := suite.sut.Execute(ctx, request)

			var validationErr *apperrors.ValidationError
			if assert.ErrorAs(t, err, &validationErr) {
				assert.Equal(t, "params.pageToken", validationErr.Field)
			}
		})
	})

	t.Run("Given a ListTasks call with a status that is no task state", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a ValidationError on params.status without listing", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			request := a2aTextRequest(a2a.MethodListTasks, "")
			request.Params.Status = "TASK_STATE_SLEEPING"

			_, err := suite.sut.Execute(ctx, request)

			var validationErr *apperrors.ValidationError
			if assert.ErrorAs(t, err, &validationErr) {
				assert.Equal(t, "params.status", validationErr.Field)
			}
		})
	})

	t.Run("Given a ListTasks call whose listing fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().List(ctx, gomock.Any()).Return(nil, int64(0), errors.New("db blew"))
		}

		t.Run("Should return an InternalError a2a_task_list_failed carrying the cause", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, a2aTextRequest(a2a.MethodListTasks, ""))

			var internalErr *apperrors.InternalError
			if assert.ErrorAs(t, err, &internalErr) {
				assert.Equal(t, "a2a_task_list_failed", internalErr.Code)
				assert.ErrorContains(t, internalErr.Cause, "db blew")
			}
		})
	})

	t.Run("Given a ListTasks call without a caller id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Unauthorized without listing", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(context.Background(), a2aTextRequest(a2a.MethodListTasks, ""))

			var unauthorizedErr *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
		})
	})

	t.Run("Given a ListTasks call for page 2 of 10 in a context and state", func(t *testing.T) {
		t.Parallel()

		expectedFilter := &interfaces.A2ATaskFilter{
			OwnerId:        a2aCallerId,
			ConversationId: lo.ToPtr("ctx-1"),
			State:          lo.ToPtr(interfaces.A2ATaskStateCompleted),
			Offset:         10,
			Limit:          10,
		}
		tasks := []interfaces.A2ATask{
			interfaces.A2ATask{Id: "task-1", ConversationId: "ctx-1"},
		}

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().List(ctx, expectedFilter).Return(tasks, int64(11), nil)
		}
		newRequest := func() *requests.HandleA2AMessageRequest {
			request := a2aTextRequest(a2a.MethodListTasks, "")
			request.Params.PageSize = lo.ToPtr(10)
			request.Params.PageToken = "2"
			request.Params.ContextId = "ctx-1"
			request.Params.Status = a2a.TaskStateCompleted
			return request
		}

		t.Run("Should list the caller's tasks with the filter the params ask for and map the page", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(ctx, newRequest())

			assert.NoError(t, err)
			result := listTasksResult(t, resp)
			if assert.Len(t, result.Tasks, 1) {
				assert.Equal(t, "task-1", result.Tasks[0].Id)
			}
			assert.Equal(t, 10, result.PageSize)
			assert.Equal(t, 11, result.TotalSize)
			assert.Empty(t, result.NextPageToken)
			assert.False(t, resp.TurnServed)
		})
	})

	t.Run("Given a SendMessage with returnImmediately that creates a new paid task", func(t *testing.T) {
		t.Parallel()

		// Each case builds its own payment: validation normalizes it in place.
		newPayment := func() *requests.TurnPaymentRequest {
			return &requests.TurnPaymentRequest{
				Method:       enums.PaymentMethodX402,
				Payload:      json.RawMessage(`{"x402Version":2}`),
				Requirements: json.RawMessage(`{"network":"eip155:80002"}`),
			}
		}
		newRequest := func() *requests.HandleA2AMessageRequest {
			request := returnImmediatelyRequest(" hello ", "ctx-1")
			request.Payment = newPayment()
			return request
		}
		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().Get(ctx, gomock.Any(), a2aCallerId).Return(nil, nil)
			suite.mockConversationResolver.EXPECT().Resolve(ctx, "ctx-1", a2aCallerId).Return("ctx-1", nil)
			suite.mockA2ATaskResolver.EXPECT().
				CreateOnce(ctx, gomock.Any()).
				DoAndReturn(func(_ context.Context, task *interfaces.A2ATask) (*interfaces.A2ATask, bool, error) {
					return task, true, nil
				})
		}

		t.Run("Should create the caller's task with the trimmed text and the payment, without running a turn",
			func(t *testing.T) {
				t.Parallel()

				suite := WhenHandlingA2AMessageBeforeEach(t)
				suite.mockA2ATaskResolver.EXPECT().Get(ctx, gomock.Any(), a2aCallerId).Return(nil, nil)
				suite.mockConversationResolver.EXPECT().Resolve(ctx, "ctx-1", a2aCallerId).Return("ctx-1", nil)
				var created *interfaces.A2ATask
				suite.mockA2ATaskResolver.EXPECT().
					CreateOnce(ctx, gomock.Any()).
					DoAndReturn(func(_ context.Context, task *interfaces.A2ATask) (*interfaces.A2ATask, bool, error) {
						created = task
						return task, true, nil
					})

				_, err := suite.sut.Execute(ctx, newRequest())

				assert.NoError(t, err)
				if assert.NotNil(t, created) {
					assert.Equal(t, &interfaces.A2ATask{
						Id:             created.Id,
						OwnerId:        a2aCallerId,
						ConversationId: "ctx-1",
						State:          interfaces.A2ATaskStateSubmitted,
						Input: interfaces.A2ATaskInput{
							Inputs: []interfaces.A2ATaskMessage{{Role: "user", Content: "hello"}},
							Payment: &interfaces.A2ATaskPayment{
								Method:       enums.PaymentMethodX402,
								Payload:      json.RawMessage(`{"x402Version":2}`),
								Requirements: json.RawMessage(`{"network":"eip155:80002"}`),
							},
						},
					}, created)
				}
			},
		)

		t.Run("Should answer the submitted task as served, with no receipt yet", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(ctx, newRequest())

			assert.NoError(t, err)
			if assert.NotNil(t, resp) {
				assert.True(t, resp.TurnServed)
				assert.Empty(t, resp.PaymentReceipt)
				if result, ok := resp.Response.Result.(*a2a.SendMessageResult); assert.True(t, ok) &&
					assert.NotNil(t, result.Task) {
					assert.Equal(t, a2a.TaskStateSubmitted, result.Task.Status.State)
					assert.Equal(t, "ctx-1", result.Task.ContextId)
					assert.Nil(t, result.Message)
				}
			}
		})
	})

	t.Run("Given the same messageId sent by two callers", func(t *testing.T) {
		t.Parallel()

		// captureTaskId submits m-1 as callerId, finding no task, and returns the id it looked up.
		captureTaskId := func(t *testing.T, callerId string) string {
			suite := WhenHandlingA2AMessageBeforeEach(t)
			callerCtx := helpers.ContextWithCallerId(context.Background(), callerId)
			var taskId string
			suite.mockA2ATaskResolver.EXPECT().
				Get(callerCtx, gomock.Any(), callerId).
				DoAndReturn(func(_ context.Context, id string, _ string) (*interfaces.A2ATask, error) {
					taskId = id
					return nil, nil
				})
			suite.mockConversationResolver.EXPECT().Resolve(callerCtx, "", callerId).Return("ctx-1", nil)
			suite.mockA2ATaskResolver.EXPECT().
				CreateOnce(callerCtx, gomock.Any()).
				DoAndReturn(func(_ context.Context, task *interfaces.A2ATask) (*interfaces.A2ATask, bool, error) {
					return task, true, nil
				})

			_, err := suite.sut.Execute(callerCtx, returnImmediatelyRequest("hello", ""))

			assert.NoError(t, err)
			return taskId
		}

		t.Run("Should derive the same task id for one caller and a different one for the other", func(t *testing.T) {
			t.Parallel()

			first := captureTaskId(t, "0xalice")

			assert.Equal(t, first, captureTaskId(t, "0xalice"))
			assert.NotEqual(t, first, captureTaskId(t, "0xbob"))
		})
	})

	t.Run("Given a SendMessage with returnImmediately resubmitting a message", func(t *testing.T) {
		t.Parallel()

		task := &interfaces.A2ATask{Id: "task-1", State: interfaces.A2ATaskStateWorking}

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().Get(ctx, gomock.Any(), a2aCallerId).Return(task, nil)
		}

		t.Run("Should answer the stored task without resolving a conversation or serving a turn", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(ctx, returnImmediatelyRequest("hello", "ctx-other"))

			assert.NoError(t, err)
			if assert.NotNil(t, resp) {
				assert.False(t, resp.TurnServed)
				if result, ok := resp.Response.Result.(*a2a.SendMessageResult); assert.True(t, ok) &&
					assert.NotNil(t, result.Task) {
					assert.Equal(t, "task-1", result.Task.Id)
					assert.Equal(t, a2a.TaskStateWorking, result.Task.Status.State)
				}
			}
		})
	})

	t.Run("Given a concurrent resubmission that created the task first", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().Get(ctx, gomock.Any(), a2aCallerId).Return(nil, nil)
			suite.mockConversationResolver.EXPECT().Resolve(ctx, "ctx-1", a2aCallerId).Return("ctx-1", nil)
			suite.mockA2ATaskResolver.EXPECT().
				CreateOnce(ctx, gomock.Any()).
				DoAndReturn(func(_ context.Context, task *interfaces.A2ATask) (*interfaces.A2ATask, bool, error) {
					stored := *task
					stored.State = interfaces.A2ATaskStateWorking
					return &stored, false, nil
				})
		}

		t.Run("Should answer the stored task without serving a turn, so only one call serves it", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(ctx, returnImmediatelyRequest("hello", "ctx-1"))

			assert.NoError(t, err)
			if assert.NotNil(t, resp) {
				assert.False(t, resp.TurnServed)
			}
		})
	})

	t.Run("Given a SendMessage with returnImmediately and no contextId", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().Get(ctx, gomock.Any(), a2aCallerId).Return(nil, nil)
			// An empty key lets the resolver pick a random id.
			suite.mockConversationResolver.EXPECT().Resolve(ctx, "", a2aCallerId).Return("random-conversation", nil)
			suite.mockA2ATaskResolver.EXPECT().
				CreateOnce(ctx, gomock.Any()).
				DoAndReturn(func(_ context.Context, task *interfaces.A2ATask) (*interfaces.A2ATask, bool, error) {
					return task, true, nil
				})
		}

		t.Run("Should let the resolver start a conversation and answer its id as the contextId", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(ctx, returnImmediatelyRequest("hello", ""))

			assert.NoError(t, err)
			if result, ok := resp.Response.Result.(*a2a.SendMessageResult); assert.True(t, ok) &&
				assert.NotNil(t, result.Task) {
				assert.Equal(t, "random-conversation", result.Task.ContextId)
			}
		})
	})

	t.Run("Given a SendMessage with returnImmediately whose conversation cannot be claimed", func(t *testing.T) {
		t.Parallel()

		refusals := []struct {
			name string
			err  error
			code string
		}{
			{"taken by another caller", apperrors.ErrConversationUnavailable, "conversation_unavailable"},
			{"on an agent that is not minted", apperrors.ErrAgentNotMinted, "agent_not_minted"},
		}
		for _, refusal := range refusals {
			t.Run("Should return a ConflictError "+refusal.code+" without creating the task when "+refusal.name,
				func(t *testing.T) {
					t.Parallel()

					suite := WhenHandlingA2AMessageBeforeEach(t)
					suite.mockA2ATaskResolver.EXPECT().Get(ctx, gomock.Any(), a2aCallerId).Return(nil, nil)
					suite.mockConversationResolver.EXPECT().
						Resolve(ctx, "ctx-1", a2aCallerId).
						Return("", fmt.Errorf("resolve: %w", refusal.err))

					_, err := suite.sut.Execute(ctx, returnImmediatelyRequest("hello", "ctx-1"))

					var conflictErr *apperrors.ConflictError
					if assert.ErrorAs(t, err, &conflictErr) {
						assert.Equal(t, refusal.code, conflictErr.Code)
					}
				},
			)
		}

		t.Run(
			"Should return an InternalError a2a_task_submit_failed when resolving fails otherwise",
			func(t *testing.T) {
				t.Parallel()

				suite := WhenHandlingA2AMessageBeforeEach(t)
				suite.mockA2ATaskResolver.EXPECT().Get(ctx, gomock.Any(), a2aCallerId).Return(nil, nil)
				suite.mockConversationResolver.EXPECT().
					Resolve(ctx, "ctx-1", a2aCallerId).
					Return("", errors.New("db blew"))

				_, err := suite.sut.Execute(ctx, returnImmediatelyRequest("hello", "ctx-1"))

				var internalErr *apperrors.InternalError
				if assert.ErrorAs(t, err, &internalErr) {
					assert.Equal(t, "a2a_task_submit_failed", internalErr.Code)
				}
			},
		)
	})

	t.Run("Given a SendMessage with returnImmediately whose task cannot be stored", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an InternalError a2a_task_submit_failed when the lookup fails", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			suite.mockA2ATaskResolver.EXPECT().Get(ctx, gomock.Any(), a2aCallerId).Return(nil, errors.New("db blew"))

			_, err := suite.sut.Execute(ctx, returnImmediatelyRequest("hello", "ctx-1"))

			var internalErr *apperrors.InternalError
			if assert.ErrorAs(t, err, &internalErr) {
				assert.Equal(t, "a2a_task_submit_failed", internalErr.Code)
			}
		})

		t.Run("Should return an InternalError a2a_task_submit_failed when creating fails", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			suite.mockA2ATaskResolver.EXPECT().Get(ctx, gomock.Any(), a2aCallerId).Return(nil, nil)
			suite.mockConversationResolver.EXPECT().Resolve(ctx, "ctx-1", a2aCallerId).Return("ctx-1", nil)
			suite.mockA2ATaskResolver.EXPECT().CreateOnce(ctx, gomock.Any()).Return(nil, false, errors.New("db blew"))

			_, err := suite.sut.Execute(ctx, returnImmediatelyRequest("hello", "ctx-1"))

			var internalErr *apperrors.InternalError
			if assert.ErrorAs(t, err, &internalErr) {
				assert.Equal(t, "a2a_task_submit_failed", internalErr.Code)
				assert.ErrorContains(t, internalErr.Cause, "db blew")
			}
		})
	})

	t.Run("Given a SendMessage with returnImmediately without a caller id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Unauthorized without looking the task up", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(context.Background(), returnImmediatelyRequest("hello", "ctx-1"))

			var unauthorizedErr *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
		})
	})

	t.Run("Given a SendStreamingMessage call", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer unsupported operation, never running a turn", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(ctx, a2aTextRequest(a2a.MethodSendStreamingMessage, "hi"))

			assertA2AJsonRpcCode(t, err, a2a.UnsupportedOperation)
		})
	})

	t.Run("Given a SubscribeToTask call", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer unsupported operation, never running a turn", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(ctx, a2aTextRequest(a2a.MethodSubscribeToTask, "hi"))

			assertA2AJsonRpcCode(t, err, a2a.UnsupportedOperation)
		})
	})

	t.Run("Given a CreateTaskPushNotificationConfig call", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer push notifications not supported", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(ctx, a2aTextRequest(a2a.MethodCreateTaskPushNotificationConfig, "hi"))

			assertA2AJsonRpcCode(t, err, a2a.PushNotificationNotSupported)
		})
	})

	t.Run("Given a GetTaskPushNotificationConfig call", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer push notifications not supported", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(ctx, a2aTextRequest(a2a.MethodGetTaskPushNotificationConfig, "hi"))

			assertA2AJsonRpcCode(t, err, a2a.PushNotificationNotSupported)
		})
	})

	t.Run("Given a ListTaskPushNotificationConfigs call", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer push notifications not supported", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(ctx, a2aTextRequest(a2a.MethodListTaskPushNotificationConfigs, "hi"))

			assertA2AJsonRpcCode(t, err, a2a.PushNotificationNotSupported)
		})
	})

	t.Run("Given a DeleteTaskPushNotificationConfig call", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer push notifications not supported", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(ctx, a2aTextRequest(a2a.MethodDeleteTaskPushNotificationConfig, "hi"))

			assertA2AJsonRpcCode(t, err, a2a.PushNotificationNotSupported)
		})
	})

	t.Run("Given a GetExtendedAgentCard call", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer unsupported operation", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(ctx, a2aTextRequest(a2a.MethodGetExtendedAgentCard, "hi"))

			assertA2AJsonRpcCode(t, err, a2a.UnsupportedOperation)
		})
	})

	t.Run("Given an unknown method", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer method not found", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(ctx, a2aTextRequest("DoSomething", "hi"))

			assertA2AJsonRpcCode(t, err, apperrors.JsonRpcMethodNotFound)
		})
	})

	t.Run("Given a SendMessage whose agent turn fails", func(t *testing.T) {
		t.Parallel()

		request := a2aTextRequest(a2a.MethodSendMessage, "hello")
		turn := &interfaces.ResponseTurn{Inputs: []interfaces.ResponseTurnInput{{Role: "user", Content: "hello"}}}

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockResponseDriver.EXPECT().
				Drive(helpers.WithA2ATurn(ctx), turn).
				Return(nil, apperrors.NewConflictError("conversation_unavailable", "taken"))
		}

		t.Run("Should return the turn's error unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request)

			var conflictErr *apperrors.ConflictError
			if assert.ErrorAs(t, err, &conflictErr) {
				assert.Equal(t, "conversation_unavailable", conflictErr.Code)
			}
		})
	})

	t.Run("Given a SendMessage whose agent turn completes", func(t *testing.T) {
		t.Parallel()

		request := a2aTextRequest(a2a.MethodSendMessage, "hello")
		turn := &interfaces.ResponseTurn{Inputs: []interfaces.ResponseTurnInput{{Role: "user", Content: "hello"}}}
		result := &interfaces.ResponseTurnResult{ConversationKey: "ctx-1", Completed: true, Reply: "hi there"}

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockResponseDriver.EXPECT().Drive(helpers.WithA2ATurn(ctx), turn).Return(result, nil)
		}

		t.Run("Should map the turn result onto a JSON-RPC SendMessage result", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
			if assert.NotNil(t, resp) {
				assert.True(t, resp.TurnServed)
				if sendMessageResult, ok := resp.Response.Result.(*a2a.SendMessageResult); assert.True(t, ok) {
					assert.Equal(t, "ctx-1", sendMessageResult.Message.ContextId)
					assert.Equal(t, []a2a.Part{{Text: "hi there"}}, sendMessageResult.Message.Parts)
				}
			}
		})
	})

	t.Run("Given a SendMessage whose payment fails validation", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error without running a turn", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			request := a2aTextRequest(a2a.MethodSendMessage, "hello")
			request.Payment = &requests.TurnPaymentRequest{Method: enums.PaymentMethodX402}

			_, err := suite.sut.Execute(ctx, request)

			var validationErr *apperrors.ValidationError
			if assert.ErrorAs(t, err, &validationErr) {
				assert.Equal(t, "payment.payload", validationErr.Field)
			}
		})
	})

	t.Run("Given a paid SendMessage whose turn settles", func(t *testing.T) {
		t.Parallel()

		payment := &requests.TurnPaymentRequest{
			Method:       enums.PaymentMethodX402,
			Payload:      json.RawMessage(`{"x402Version":2}`),
			Requirements: json.RawMessage(`{"network":"eip155:80002"}`),
		}
		receipt := json.RawMessage(`{"success":true,"transaction":"0xtxhash"}`)
		turn := &interfaces.ResponseTurn{
			Inputs:  []interfaces.ResponseTurnInput{{Role: "user", Content: "hello"}},
			Payment: payment.ToPayment(),
		}
		result := &interfaces.ResponseTurnResult{
			ConversationKey: "ctx-1",
			Completed:       true,
			Reply:           "hi",
			PaymentReceipt:  receipt,
		}

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockResponseDriver.EXPECT().Drive(helpers.WithA2ATurn(ctx), turn).Return(result, nil)
		}

		t.Run("Should hand the payment to the turn and return its receipt", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)
			request := a2aTextRequest(a2a.MethodSendMessage, "hello")
			request.Payment = payment

			resp, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
			if assert.NotNil(t, resp) {
				assert.True(t, resp.TurnServed)
				assert.JSONEq(t, string(receipt), string(resp.PaymentReceipt))
			}
		})
	})

	t.Run("Given a SendMessage whose message names a task the caller does not have", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().Get(ctx, "task-1", a2aCallerId).Return(nil, nil)
		}

		t.Run("Should answer JSON-RPC task not found without running a turn", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, followUpRequest(" task-1 "))

			assertA2AJsonRpcCode(t, err, a2a.TaskNotFound)
		})
	})

	t.Run("Given a SendMessage whose message names one of the caller's tasks", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().
				Get(ctx, "task-1", a2aCallerId).
				Return(&interfaces.A2ATask{Id: "task-1", State: interfaces.A2ATaskStateCompleted}, nil)
		}

		t.Run("Should answer unsupported operation, as a task takes no follow-up message", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, followUpRequest("task-1"))

			assertA2AJsonRpcCode(t, err, a2a.UnsupportedOperation)
		})
	})

	t.Run("Given a SendMessage naming a task whose lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockA2ATaskResolver.EXPECT().Get(ctx, "task-1", a2aCallerId).Return(nil, errors.New("db down"))
		}

		t.Run("Should return an InternalError a2a_task_lookup_failed without running a turn", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, followUpRequest("task-1"))

			var internalErr *apperrors.InternalError
			if assert.ErrorAs(t, err, &internalErr) {
				assert.Equal(t, "a2a_task_lookup_failed", internalErr.Code)
			}
		})
	})
}
