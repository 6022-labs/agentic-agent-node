package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	payment_models "github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/clients"
	services "github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/services/reasoning"
	clients_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_http_runtime_mocks/clients_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenSendingA2AMessageTestingSuite struct {
	sut *services.HttpA2AMessageClient

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenSendingA2AMessageBeforeEach(t *testing.T) *WhenSendingA2AMessageTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenSendingA2AMessageTestingSuite{
		sut:        services.NewHttpA2AMessageClient(mockClient),
		mockClient: mockClient,
	}
}

func a2aRuntimeAnswer(status int, body string) *clients.PostInternalA2aResponse {
	return &clients.PostInternalA2aResponse{
		HTTPResponse: &http.Response{StatusCode: status, Header: http.Header{}},
		Body:         []byte(body),
	}
}

func TestWhenSendingA2AMessage(t *testing.T) {
	t.Parallel()

	body := json.RawMessage(`{"jsonrpc":"2.0","id":"1","method":"SendMessage"}`)
	payment := &payment_models.ExternalPaymentReceivePayment{
		Method:       "x402",
		Payload:      json.RawMessage(`{"x402Version":2}`),
		Requirements: json.RawMessage(`{"network":"eip155:80002"}`),
	}
	payload := &models.ExternalA2AMessagePayload{Request: body, Payment: payment, Version: "1.0"}

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSendingA2AMessageTestingSuite) {
			suite.mockClient.EXPECT().
				PostInternalA2aWithBodyWithResponse(gomock.Any(), gomock.Any(), "application/json", gomock.Any()).
				Return(nil, errors.New("runtime down"))
		}

		t.Run("Should map the transport error onto an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSendingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Send(context.Background(), payload)

			var unavailableErr *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &unavailableErr) {
				assert.Equal(t, "runtime_unavailable", unavailableErr.Code)
			}
		})
	})

	t.Run("Given the runtime answers 500", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSendingA2AMessageTestingSuite) {
			suite.mockClient.EXPECT().
				PostInternalA2aWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&clients.PostInternalA2aResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusInternalServerError},
					Body:         []byte(`{"code":"internal_error","message":"m"}`),
				}, nil)
		}

		t.Run("Should map the 500 onto an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSendingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Send(context.Background(), payload)

			var unavailableErr *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &unavailableErr) {
				assert.Equal(t, "runtime_unavailable", unavailableErr.Code)
			}
		})
	})

	t.Run("Given an A2A version and a payment", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSendingA2AMessageTestingSuite) {
			suite.mockClient.EXPECT().
				PostInternalA2aWithBodyWithResponse(
					gomock.Any(),
					gomock.Cond(func(params *clients.PostInternalA2aParams) bool {
						return params.A2AVersion != nil && *params.A2AVersion == "1.0"
					}),
					"application/json",
					gomock.Cond(func(reader io.Reader) bool {
						raw, _ := io.ReadAll(reader)
						var sent map[string]json.RawMessage
						return json.Unmarshal(raw, &sent) == nil &&
							string(sent["request"]) == string(body) &&
							strings.Contains(string(sent["payment"]), `"method":"x402"`)
					}),
				).
				Return(a2aRuntimeAnswer(http.StatusOK, `{"response":{}}`), nil)
		}

		t.Run("Should wrap the call with its payment and send the A2A-Version header", func(t *testing.T) {
			t.Parallel()

			suite := WhenSendingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Send(context.Background(), payload)

			assert.NoError(t, err)
		})
	})

	t.Run("Given no A2A version", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSendingA2AMessageTestingSuite) {
			suite.mockClient.EXPECT().
				PostInternalA2aWithBodyWithResponse(
					gomock.Any(),
					gomock.Cond(func(params *clients.PostInternalA2aParams) bool { return params.A2AVersion == nil }),
					gomock.Any(),
					gomock.Any(),
				).
				Return(a2aRuntimeAnswer(http.StatusOK, `{"response":{}}`), nil)
		}

		t.Run("Should send no A2A-Version header", func(t *testing.T) {
			t.Parallel()

			suite := WhenSendingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Send(context.Background(), &models.ExternalA2AMessagePayload{Request: body})

			assert.NoError(t, err)
		})
	})

	t.Run("Given the runtime refuses the payment", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSendingA2AMessageTestingSuite) {
			suite.mockClient.EXPECT().
				PostInternalA2aWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(a2aRuntimeAnswer(http.StatusPaymentRequired, `{"code":"settlement_failed","message":"m"}`), nil)
		}

		t.Run("Should return the PaymentRequiredError with its code", func(t *testing.T) {
			t.Parallel()

			suite := WhenSendingA2AMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Send(context.Background(), payload)

			var paymentRequiredErr *apperrors.PaymentRequiredError
			if assert.ErrorAs(t, err, &paymentRequiredErr) {
				assert.Equal(t, apperrors.SettlementFailedCode, paymentRequiredErr.Code)
			}
		})
	})

	t.Run("Given the runtime answers without serving a turn", func(t *testing.T) {
		t.Parallel()

		answer := `{"jsonrpc":"2.0","id":"1","error":{"code":-32001}}`

		initSuite := func(suite *WhenSendingA2AMessageTestingSuite) {
			suite.mockClient.EXPECT().
				PostInternalA2aWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(a2aRuntimeAnswer(http.StatusOK, `{"response":`+answer+`,"turnServed":false}`), nil)
		}

		t.Run("Should return its answer, not served", func(t *testing.T) {
			t.Parallel()

			suite := WhenSendingA2AMessageBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Send(context.Background(), payload)

			assert.NoError(t, err)
			assert.Equal(t, &models.ExternalA2AMessageResultPayload{Response: json.RawMessage(answer)}, result)
		})
	})

	t.Run("Given the runtime serves a paid turn", func(t *testing.T) {
		t.Parallel()

		answer := `{"jsonrpc":"2.0","id":"1","result":{}}`
		receipt := `{"success":true}`

		initSuite := func(suite *WhenSendingA2AMessageTestingSuite) {
			suite.mockClient.EXPECT().
				PostInternalA2aWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(a2aRuntimeAnswer(
					http.StatusOK,
					`{"response":`+answer+`,"turnServed":true,"paymentReceipt":`+receipt+`}`,
				), nil)
		}

		t.Run("Should return its answer, served, with the payment receipt", func(t *testing.T) {
			t.Parallel()

			suite := WhenSendingA2AMessageBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Send(context.Background(), payload)

			assert.NoError(t, err)
			assert.Equal(
				t,
				&models.ExternalA2AMessageResultPayload{
					Response:       json.RawMessage(answer),
					TurnServed:     true,
					PaymentReceipt: json.RawMessage(receipt),
				},
				result,
			)
		})
	})
}
