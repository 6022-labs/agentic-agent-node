package use_cases_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenCreatingResponseTestingSuite struct {
	sut *use_cases.CreateResponse

	mockResponseDriver *interfaces_mocks.MockResponseDriverInterface
}

func WhenCreatingResponseBeforeEach(t *testing.T) *WhenCreatingResponseTestingSuite {
	mockController := gomock.NewController(t)
	mockResponseDriver := interfaces_mocks.NewMockResponseDriverInterface(mockController)

	return &WhenCreatingResponseTestingSuite{
		sut:                use_cases.NewCreateResponse(mockResponseDriver),
		mockResponseDriver: mockResponseDriver,
	}
}

func userInputRequest(conversationId, content string) *requests.CreateResponseRequest {
	return &requests.CreateResponseRequest{
		PreviousResponseId: conversationId,
		Input:              []requests.InputMessage{{Role: "user", Content: content}},
	}
}

func TestWhenCreatingResponse(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	turn := &interfaces.ResponseTurn{
		ConversationKey: "conv-1",
		Inputs:          []interfaces.ResponseTurnInput{{Role: "user", Content: "hello"}},
	}

	t.Run("Given an invalid request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a ValidationError without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingResponseBeforeEach(t)

			_, err := suite.sut.Execute(ctx, &requests.CreateResponseRequest{})

			var validationErr *apperrors.ValidationError
			if assert.ErrorAs(t, err, &validationErr) {
				assert.Equal(t, "input", validationErr.Field)
			}
		})
	})

	t.Run("Given the agent turn fails", func(t *testing.T) {
		t.Parallel()

		request := userInputRequest("conv-1", "hello")

		initSuite := func(suite *WhenCreatingResponseTestingSuite) {
			suite.mockResponseDriver.EXPECT().
				Drive(ctx, turn).
				Return(nil, apperrors.NewConflictError("conversation_unavailable", "taken"))
		}

		t.Run("Should return the turn's error unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingResponseBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request)

			var conflictErr *apperrors.ConflictError
			if assert.ErrorAs(t, err, &conflictErr) {
				assert.Equal(t, "conversation_unavailable", conflictErr.Code)
			}
		})
	})

	t.Run("Given the agent turn completes", func(t *testing.T) {
		t.Parallel()

		request := userInputRequest("conv-1", "hello")
		result := &interfaces.ResponseTurnResult{ConversationKey: "conv-1", Completed: true, Reply: "hi"}

		initSuite := func(suite *WhenCreatingResponseTestingSuite) {
			suite.mockResponseDriver.EXPECT().Drive(ctx, turn).Return(result, nil)
		}

		t.Run("Should map the turn result onto a Responses API response", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingResponseBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
			if assert.NotNil(t, resp) {
				assert.Equal(t, "conv-1", resp.Id)
				assert.Equal(t, "completed", resp.Status)
			}
		})
	})

	t.Run("Given a paid request whose turn settles", func(t *testing.T) {
		t.Parallel()

		payment := &requests.TurnPaymentRequest{
			Method:       enums.PaymentMethodX402,
			Payload:      json.RawMessage(`{"x402Version":2}`),
			Requirements: json.RawMessage(`{"network":"eip155:80002"}`),
		}
		receipt := json.RawMessage(`{"success":true,"transaction":"0xtxhash"}`)
		paidTurn := &interfaces.ResponseTurn{
			ConversationKey: turn.ConversationKey,
			Inputs:          turn.Inputs,
			Payment:         payment.ToPayment(),
		}
		result := &interfaces.ResponseTurnResult{
			ConversationKey: "conv-1",
			Completed:       true,
			Reply:           "hi",
			PaymentReceipt:  receipt,
		}

		initSuite := func(suite *WhenCreatingResponseTestingSuite) {
			suite.mockResponseDriver.EXPECT().Drive(ctx, paidTurn).Return(result, nil)
		}

		t.Run("Should hand the payment to the turn and return its receipt", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingResponseBeforeEach(t)
			initSuite(suite)
			request := userInputRequest("conv-1", "hello")
			request.Payment = payment

			resp, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
			if assert.NotNil(t, resp) {
				assert.JSONEq(t, string(receipt), string(resp.PaymentReceipt))
			}
		})
	})
}
