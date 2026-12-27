package use_cases_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/responses"

	payment_enums "github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

const runningTaskOwnerId = "0xowner"

type WhenHandlingA2ATaskTestingSuite struct {
	sut *use_cases.HandleA2ATask

	mockResponseDriver *interfaces_mocks.MockResponseDriverInterface
}

func WhenHandlingA2ATaskBeforeEach(t *testing.T) *WhenHandlingA2ATaskTestingSuite {
	mockController := gomock.NewController(t)

	mockResponseDriver := interfaces_mocks.NewMockResponseDriverInterface(mockController)

	return &WhenHandlingA2ATaskTestingSuite{
		sut:                use_cases.NewHandleA2ATask(mockResponseDriver),
		mockResponseDriver: mockResponseDriver,
	}
}

// drivingRequest builds a fresh request per case: validation normalizes it in place.
func drivingRequest(payment *requests.TurnPaymentRequest) *requests.HandleA2ATaskRequest {
	request := &requests.HandleA2ATaskRequest{
		OwnerId:        runningTaskOwnerId,
		ConversationId: "ctx-1",
		Inputs:         []requests.HandleA2ATaskInputRequest{{Role: "user", Content: "hello"}},
	}
	if payment != nil {
		copied := *payment
		request.Payment = &copied
	}
	return request
}

// ownerTurn matches a Drive call made as the task's owner.
func ownerTurn() gomock.Matcher {
	return gomock.Cond(func(ctx context.Context) bool {
		callerId, ok := helpers.CallerIdFromContext(ctx)
		return ok && callerId == runningTaskOwnerId && helpers.A2ATurnCaller(ctx) == callerId
	})
}

func TestWhenHandlingA2ATask(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	payment := &requests.TurnPaymentRequest{
		Method:       payment_enums.PaymentMethodX402,
		Payload:      json.RawMessage(`{"x402Version":2}`),
		Requirements: json.RawMessage(`{"network":"eip155:80002"}`),
	}
	receipt := json.RawMessage(`{"success":true,"transaction":"0xtxhash"}`)

	t.Run("Given a task without a conversation", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a ValidationError on conversationId without driving it", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2ATaskBeforeEach(t)
			request := drivingRequest(nil)
			request.ConversationId = ""

			_, err := suite.sut.Execute(ctx, request)

			var validationErr *apperrors.ValidationError
			if assert.ErrorAs(t, err, &validationErr) {
				assert.Equal(t, "conversationId", validationErr.Field)
			}
		})
	})

	t.Run("Given an unpaid task", func(t *testing.T) {
		t.Parallel()

		expectedTurn := &interfaces.ResponseTurn{
			ConversationKey: "ctx-1",
			Inputs:          []interfaces.ResponseTurnInput{{Role: "user", Content: "hello"}},
		}

		initSuite := func(suite *WhenHandlingA2ATaskTestingSuite) {
			suite.mockResponseDriver.EXPECT().
				Drive(ownerTurn(), expectedTurn).
				Return(&interfaces.ResponseTurnResult{ConversationKey: "ctx-1", Completed: true, Reply: "hi"}, nil)
		}

		t.Run(
			"Should run the turn as its owner in its conversation and return the reply without receipts",
			func(t *testing.T) {
				t.Parallel()

				suite := WhenHandlingA2ATaskBeforeEach(t)
				initSuite(suite)

				result, err := suite.sut.Execute(ctx, drivingRequest(nil))

				assert.NoError(t, err)
				assert.Equal(t, &responses.HandleA2ATaskResponse{Completed: true, Reply: "hi"}, result)
			},
		)
	})

	t.Run("Given the turn fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingA2ATaskTestingSuite) {
			suite.mockResponseDriver.EXPECT().
				Drive(gomock.Any(), gomock.Any()).
				Return(nil, apperrors.NewPaymentRequiredError(apperrors.SettlementFailedCode, "not settled", nil))
		}

		t.Run("Should return the turn's error unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2ATaskBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, drivingRequest(payment))

			var paymentRequiredErr *apperrors.PaymentRequiredError
			if assert.ErrorAs(t, err, &paymentRequiredErr) {
				assert.Equal(t, apperrors.SettlementFailedCode, paymentRequiredErr.Code)
			}
		})
	})

	t.Run("Given a paid task whose turn settles", func(t *testing.T) {
		t.Parallel()

		expectedTurn := &interfaces.ResponseTurn{
			ConversationKey: "ctx-1",
			Inputs:          []interfaces.ResponseTurnInput{{Role: "user", Content: "hello"}},
			Payment: &payment_interfaces.PaymentReceivePayment{
				Method:       payment.Method,
				Payload:      payment.Payload,
				Requirements: payment.Requirements,
			},
		}
		expectedResult := &responses.HandleA2ATaskResponse{Completed: true, Reply: "hi", PaymentReceipt: receipt}

		expectTurn := func(suite *WhenHandlingA2ATaskTestingSuite) {
			suite.mockResponseDriver.EXPECT().
				Drive(ownerTurn(), expectedTurn).
				Return(&interfaces.ResponseTurnResult{
					ConversationKey: "ctx-1",
					Completed:       true,
					Reply:           "hi",
					PaymentReceipt:  receipt,
				}, nil)
		}

		t.Run(
			"Should hand the payment to the turn and return the result with its receipt",
			func(t *testing.T) {
				t.Parallel()

				suite := WhenHandlingA2ATaskBeforeEach(t)
				expectTurn(suite)

				result, err := suite.sut.Execute(ctx, drivingRequest(payment))

				assert.NoError(t, err)
				assert.Equal(t, expectedResult, result)
			},
		)
	})
}
