package use_cases_test

import (
	"context"
	"encoding/json"
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	payment_models "github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/reasoning_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenSendingA2AMessageTestingSuite struct {
	sut *use_cases.SendA2AMessage

	mockA2AMessageClient *interfaces_mocks.MockA2AMessageClientInterface
}

func WhenSendingA2AMessageBeforeEach(t *testing.T) *WhenSendingA2AMessageTestingSuite {
	mockController := gomock.NewController(t)

	mockA2AMessageClient := interfaces_mocks.NewMockA2AMessageClientInterface(mockController)

	return &WhenSendingA2AMessageTestingSuite{
		sut:                  use_cases.NewSendA2AMessage(mockA2AMessageClient),
		mockA2AMessageClient: mockA2AMessageClient,
	}
}

func TestWhenSendingA2AMessage(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	payment := &payment_models.ExternalPaymentReceivePayment{
		Method:       "x402",
		Payload:      json.RawMessage(`{"x402Version":2}`),
		Requirements: json.RawMessage(`{"network":"eip155:80002"}`),
	}
	request := &requests.SendA2AMessageRequest{
		Body:    json.RawMessage(`{"jsonrpc":"2.0","id":"1","method":"SendMessage"}`),
		Version: "1.0",
		Payment: payment,
	}
	payload := &models.ExternalA2AMessagePayload{Request: request.Body, Payment: payment, Version: "1.0"}

	t.Run("Given a body that is not JSON", func(t *testing.T) {
		t.Parallel()

		// No Send expectation: calling the runtime would fail the mock.
		t.Run("Should return the invalid_json BadRequestError without calling the runtime", func(t *testing.T) {
			t.Parallel()

			suite := WhenSendingA2AMessageBeforeEach(t)

			_, err := suite.sut.Execute(ctx, &requests.SendA2AMessageRequest{Body: json.RawMessage(`{`)})

			var badRequestErr *apperrors.BadRequestError
			if assert.ErrorAs(t, err, &badRequestErr) {
				assert.Equal(t, "invalid_json", badRequestErr.Code)
			}
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSendingA2AMessageTestingSuite) {
			suite.mockA2AMessageClient.EXPECT().
				Send(ctx, payload).
				Return(nil, apperrors.NewUnavailableError("runtime_unavailable", "the runtime is unavailable", nil))
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenSendingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request)

			var unavailableErr *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &unavailableErr) {
				assert.Equal(t, "runtime_unavailable", unavailableErr.Code)
			}
		})
	})

	t.Run("Given the runtime serves a paid turn", func(t *testing.T) {
		t.Parallel()

		answer := json.RawMessage(`{"jsonrpc":"2.0","id":"1","result":{}}`)
		receipt := json.RawMessage(`{"success":true}`)

		initSuite := func(suite *WhenSendingA2AMessageTestingSuite) {
			suite.mockA2AMessageClient.EXPECT().
				Send(ctx, payload).
				Return(&models.ExternalA2AMessageResultPayload{
					Response:       answer,
					TurnServed:     true,
					PaymentReceipt: receipt,
				}, nil)
		}

		t.Run("Should return its answer, whether it served a turn, and the payment receipt", func(t *testing.T) {
			t.Parallel()

			suite := WhenSendingA2AMessageBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
			assert.Equal(
				t,
				&responses.SendA2AMessageResponse{Body: answer, TurnServed: true, PaymentReceipt: receipt},
				resp,
			)
		})
	})
}
