package use_cases_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenHandlingA2AMessageTestingSuite struct {
	sut *use_cases.HandleA2AMessage

	mockResponseDriver *interfaces_mocks.MockResponseDriverInterface
}

func WhenHandlingA2AMessageBeforeEach(t *testing.T) *WhenHandlingA2AMessageTestingSuite {
	mockController := gomock.NewController(t)
	mockResponseDriver := interfaces_mocks.NewMockResponseDriverInterface(mockController)

	return &WhenHandlingA2AMessageTestingSuite{
		sut:                use_cases.NewHandleA2AMessage(mockResponseDriver),
		mockResponseDriver: mockResponseDriver,
	}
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

	ctx := context.Background()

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

	t.Run("Given a GetTask call", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer task not found, never running a turn", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(ctx, a2aTextRequest(a2a.MethodGetTask, "hi"))

			assertA2AJsonRpcCode(t, err, a2a.TaskNotFound)
		})
	})

	t.Run("Given a CancelTask call", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer task not found, never running a turn", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(ctx, a2aTextRequest(a2a.MethodCancelTask, "hi"))

			assertA2AJsonRpcCode(t, err, a2a.TaskNotFound)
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

	t.Run("Given ListTasks without a page size", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an empty first page of 50", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			resp, err := suite.sut.Execute(ctx, a2aTextRequest(a2a.MethodListTasks, ""))

			assert.NoError(t, err)
			result := listTasksResult(t, resp)
			assert.NotNil(t, result.Tasks)
			assert.Empty(t, result.Tasks)
			assert.Equal(t, 50, result.PageSize)
			assert.Equal(t, 0, result.TotalSize)
		})

		t.Run("Should not flag a turn as served", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			resp, err := suite.sut.Execute(ctx, a2aTextRequest(a2a.MethodListTasks, ""))

			assert.NoError(t, err)
			assert.False(t, resp.TurnServed)
		})
	})

	t.Run("Given ListTasks with a page size over 100", func(t *testing.T) {
		t.Parallel()

		request := a2aTextRequest(a2a.MethodListTasks, "")
		pageSize := 500
		request.Params.PageSize = &pageSize

		t.Run("Should cap the page size at 100", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2AMessageBeforeEach(t)

			resp, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
			assert.Equal(t, 100, listTasksResult(t, resp).PageSize)
		})
	})

	t.Run("Given a SendMessage whose agent turn fails", func(t *testing.T) {
		t.Parallel()

		request := a2aTextRequest(a2a.MethodSendMessage, "hello")
		turn := &interfaces.ResponseTurn{Inputs: []interfaces.ResponseTurnInput{{Role: "user", Content: "hello"}}}

		initSuite := func(suite *WhenHandlingA2AMessageTestingSuite) {
			suite.mockResponseDriver.EXPECT().
				Drive(ctx, turn).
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
			suite.mockResponseDriver.EXPECT().Drive(ctx, turn).Return(result, nil)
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
			suite.mockResponseDriver.EXPECT().Drive(ctx, turn).Return(result, nil)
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
}
