package reasoning_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	payment_models "github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mvc/reasoning"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mvc/reasoning/middlewares"
	use_cases_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/reasoning_mocks/use_cases_mocks"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

const a2aVersionHeader = "A2A-Version"

const a2aBody = `{"jsonrpc":"2.0","id":"1","method":"SendMessage","params":{}}`

// The X-Test headers expose the locals the x402 gate shares with the handler.
const (
	notBillableHeader     = "X-Test-Not-Billable"
	paymentReceiptHeader  = "X-Test-Payment-Receipt"
	paymentRequiredHeader = "X-Test-Payment-Required"
)

// gatePayment is what the x402 gate leaves for the handler on a paid call.
var gatePayment = &payment_models.ExternalPaymentReceivePayment{
	Method:       "x402",
	Payload:      json.RawMessage(`{"x402Version":2}`),
	Requirements: json.RawMessage(`{"network":"eip155:80002"}`),
}

type WhenHandlingAnA2AMessageTestingSuite struct {
	app *fiber.App

	mockSendA2AMessage *use_cases_mocks.MockSendA2AMessageInterface
}

func WhenHandlingAnA2AMessageBeforeEach(t *testing.T) *WhenHandlingAnA2AMessageTestingSuite {
	mockController := gomock.NewController(t)
	mockSendA2AMessage := use_cases_mocks.NewMockSendA2AMessageInterface(mockController)
	sut := reasoning.NewA2AMessageController(mockSendA2AMessage, nil, mvc.NewErrorWriter(zap.NewNop()))

	app := fiber.New()
	app.Post(reasoning.A2AMessageEndpoint, func(ctx fiber.Ctx) error {
		ctx.Locals(middlewares.VerifiedPaymentLocal, gatePayment)
		err := ctx.Next()
		if notBillable, _ := ctx.Locals(middlewares.NotBillableLocal).(bool); notBillable {
			ctx.Set(notBillableHeader, "true")
		}
		if receipt, _ := ctx.Locals(middlewares.PaymentReceiptLocal).(json.RawMessage); len(receipt) != 0 {
			ctx.Set(paymentReceiptHeader, string(receipt))
		}
		if refusal, ok := ctx.Locals(middlewares.PaymentRequiredLocal).(*apperrors.PaymentRequiredError); ok {
			ctx.Set(paymentRequiredHeader, refusal.Code)
		}
		return err
	}, sut.Handle)

	return &WhenHandlingAnA2AMessageTestingSuite{app: app, mockSendA2AMessage: mockSendA2AMessage}
}

func (s *WhenHandlingAnA2AMessageTestingSuite) post(t *testing.T, request *http.Request) *http.Response {
	t.Helper()
	resp, err := s.app.Test(request)
	assert.NoError(t, err)
	return resp
}

func (s *WhenHandlingAnA2AMessageTestingSuite) expectVersion(version string) {
	s.mockSendA2AMessage.EXPECT().
		Execute(gomock.Any(), gomock.Cond(func(request *requests.SendA2AMessageRequest) bool {
			return request.Version == version
		})).
		Return(&responses.SendA2AMessageResponse{Body: json.RawMessage(`{}`)}, nil)
}

func newA2ARequest(target string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, target, strings.NewReader(a2aBody))
	request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	return request
}

func TestWhenHandlingAnA2AMessage(t *testing.T) {
	t.Parallel()

	t.Run("Given an A2A-Version header", func(t *testing.T) {
		t.Parallel()

		t.Run("Should pass its version to the use case", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			suite.expectVersion("1.0")
			request := newA2ARequest(reasoning.A2AMessageEndpoint)
			request.Header.Set(a2aVersionHeader, "1.0")

			assert.Equal(t, http.StatusOK, suite.post(t, request).StatusCode)
		})
	})

	t.Run("Given an A2A-Version query parameter only", func(t *testing.T) {
		t.Parallel()

		t.Run("Should pass its version to the use case", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			suite.expectVersion("0.3")

			assert.Equal(
				t,
				http.StatusOK,
				suite.post(t, newA2ARequest(reasoning.A2AMessageEndpoint+"?A2A-Version=0.3")).StatusCode,
			)
		})
	})

	t.Run("Given both an A2A-Version header and query parameter", func(t *testing.T) {
		t.Parallel()

		t.Run("Should prefer the header", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			suite.expectVersion("1.0")
			request := newA2ARequest(reasoning.A2AMessageEndpoint + "?A2A-Version=0.3")
			request.Header.Set(a2aVersionHeader, "1.0")

			assert.Equal(t, http.StatusOK, suite.post(t, request).StatusCode)
		})
	})

	t.Run("Given no A2A-Version", func(t *testing.T) {
		t.Parallel()

		t.Run("Should pass an empty version", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			suite.expectVersion("")

			assert.Equal(t, http.StatusOK, suite.post(t, newA2ARequest(reasoning.A2AMessageEndpoint)).StatusCode)
		})
	})

	t.Run("Given a JSON-RPC body", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingAnA2AMessageTestingSuite) {
			suite.mockSendA2AMessage.EXPECT().
				Execute(gomock.Any(), gomock.Cond(func(request *requests.SendA2AMessageRequest) bool {
					return string(request.Body) == a2aBody
				})).
				Return(&responses.SendA2AMessageResponse{Body: json.RawMessage(`{}`)}, nil)
		}

		t.Run("Should pass it to the use case untouched", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			initSuite(suite)

			assert.Equal(t, http.StatusOK, suite.post(t, newA2ARequest(reasoning.A2AMessageEndpoint)).StatusCode)
		})
	})

	t.Run("Given the runtime fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingAnA2AMessageTestingSuite) {
			suite.mockSendA2AMessage.EXPECT().
				Execute(gomock.Any(), gomock.Any()).
				Return(nil, apperrors.NewUnavailableError("runtime_unavailable", "the runtime is unavailable", nil))
		}

		t.Run("Should answer a JSON-RPC internal error carrying the call's id", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			initSuite(suite)

			resp := suite.post(t, newA2ARequest(reasoning.A2AMessageEndpoint))

			assert.Equal(t, http.StatusOK, resp.StatusCode)
			raw, err := io.ReadAll(resp.Body)
			assert.NoError(t, err)
			var body mvc.JsonRpcErrorResponse
			if assert.NoError(t, json.Unmarshal(raw, &body)) {
				assert.Equal(t, apperrors.JsonRpcInternalError, body.Error.Code)
				assert.JSONEq(t, `"1"`, string(body.Id))
			}
		})

		t.Run("Should flag the call not billable", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			initSuite(suite)

			resp := suite.post(t, newA2ARequest(reasoning.A2AMessageEndpoint))

			assert.Equal(t, "true", resp.Header.Get(notBillableHeader))
		})
	})

	t.Run("Given the runtime answers without serving a turn", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingAnA2AMessageTestingSuite) {
			suite.mockSendA2AMessage.EXPECT().
				Execute(gomock.Any(), gomock.Any()).
				Return(&responses.SendA2AMessageResponse{Body: json.RawMessage(`{"jsonrpc":"2.0"}`)}, nil)
		}

		t.Run("Should flag the call not billable", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			initSuite(suite)

			resp := suite.post(t, newA2ARequest(reasoning.A2AMessageEndpoint))

			assert.Equal(t, "true", resp.Header.Get(notBillableHeader))
		})
	})

	t.Run("Given the runtime serves a turn", func(t *testing.T) {
		t.Parallel()

		answer := `{"jsonrpc":"2.0","id":"1","result":{"message":{"messageId":"m","role":"ROLE_AGENT","parts":[]}}}`

		initSuite := func(suite *WhenHandlingAnA2AMessageTestingSuite) {
			suite.mockSendA2AMessage.EXPECT().
				Execute(gomock.Any(), gomock.Any()).
				Return(&responses.SendA2AMessageResponse{Body: json.RawMessage(answer), TurnServed: true}, nil)
		}

		t.Run("Should write the runtime's answer verbatim as JSON", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			initSuite(suite)

			resp := suite.post(t, newA2ARequest(reasoning.A2AMessageEndpoint))

			assert.Equal(t, http.StatusOK, resp.StatusCode)
			assert.Equal(t, fiber.MIMEApplicationJSONCharsetUTF8, resp.Header.Get(fiber.HeaderContentType))
			raw, err := io.ReadAll(resp.Body)
			assert.NoError(t, err)
			assert.Equal(t, answer, string(raw))
		})

		t.Run("Should leave the call billable", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			initSuite(suite)

			resp := suite.post(t, newA2ARequest(reasoning.A2AMessageEndpoint))

			assert.Empty(t, resp.Header.Get(notBillableHeader))
		})
	})

	t.Run("Given a call the x402 gate verified a payment for", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingAnA2AMessageTestingSuite) {
			suite.mockSendA2AMessage.EXPECT().
				Execute(gomock.Any(), gomock.Cond(func(request *requests.SendA2AMessageRequest) bool {
					return request.Payment == gatePayment
				})).
				Return(&responses.SendA2AMessageResponse{
					Body:           json.RawMessage(`{"jsonrpc":"2.0","id":"1","result":{}}`),
					TurnServed:     true,
					PaymentReceipt: json.RawMessage(`{"success":true}`),
				}, nil)
		}

		t.Run("Should hand the gate's payment to the use case and its receipt back to the gate", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			initSuite(suite)

			resp := suite.post(t, newA2ARequest(reasoning.A2AMessageEndpoint))

			assert.Equal(t, http.StatusOK, resp.StatusCode)
			assert.Equal(t, `{"success":true}`, resp.Header.Get(paymentReceiptHeader))
		})
	})

	t.Run("Given the runtime refuses the payment with settlement_failed", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingAnA2AMessageTestingSuite) {
			suite.mockSendA2AMessage.EXPECT().
				Execute(gomock.Any(), gomock.Any()).
				Return(nil, apperrors.NewPaymentRequiredError(apperrors.SettlementFailedCode, "not settled", nil))
		}

		t.Run("Should leave the refusal for the gate to answer as x402", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			initSuite(suite)

			resp := suite.post(t, newA2ARequest(reasoning.A2AMessageEndpoint))

			assert.Equal(t, http.StatusPaymentRequired, resp.StatusCode)
			assert.Equal(t, apperrors.SettlementFailedCode, resp.Header.Get(paymentRequiredHeader))
		})
	})
}
