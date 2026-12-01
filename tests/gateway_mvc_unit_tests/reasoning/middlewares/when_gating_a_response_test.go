package middlewares_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mvc/reasoning/middlewares"
	payment_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/payment_mocks/services_mocks/interfaces_mocks"
	use_cases_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/payment_mocks/use_cases_mocks"
	metrics_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mvc_mocks/metrics_mocks/interfaces_mocks"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

const (
	gatePayer = "0x70997970C51812dc3A010C7d01b50e0d17dc79C8"
	gateNonce = "42"
)

type WhenGatingAResponseTestingSuite struct {
	sut *middlewares.ResponseAccessGateMiddleware

	mockAuthorizeCallerAccess      *use_cases_mocks.MockAuthorizeCallerAccessInterface
	mockPaymentReceiveAccessClient *payment_mocks.MockPaymentReceiveAccessClientInterface
	mockX402FacilitatorClient      *payment_mocks.MockX402FacilitatorClientInterface
}

func WhenGatingAResponseBeforeEach(t *testing.T) *WhenGatingAResponseTestingSuite {
	mockController := gomock.NewController(t)

	mockAuthorizeCallerAccess := use_cases_mocks.NewMockAuthorizeCallerAccessInterface(mockController)
	mockPaymentReceiveAccessClient := payment_mocks.NewMockPaymentReceiveAccessClientInterface(mockController)
	mockX402FacilitatorClient := payment_mocks.NewMockX402FacilitatorClientInterface(mockController)
	mockPaymentMetrics := metrics_mocks.NewMockPaymentMetricsInterface(mockController)
	mockPaymentMetrics.EXPECT().RecordSettled(gomock.Any(), gomock.Any()).AnyTimes()
	mockPaymentMetrics.EXPECT().RecordRejected(gomock.Any(), gomock.Any()).AnyTimes()

	sut := middlewares.NewResponseAccessGateMiddleware(
		zap.NewNop(),
		mockAuthorizeCallerAccess,
		mockPaymentReceiveAccessClient,
		mockX402FacilitatorClient,
		mockPaymentMetrics,
		mvc.NewErrorWriter(zap.NewNop()),
	)

	return &WhenGatingAResponseTestingSuite{
		sut:                            sut,
		mockAuthorizeCallerAccess:      mockAuthorizeCallerAccess,
		mockPaymentReceiveAccessClient: mockPaymentReceiveAccessClient,
		mockX402FacilitatorClient:      mockX402FacilitatorClient,
	}
}

// serve runs one request through the gate in front of handler and returns the status.
func (s *WhenGatingAResponseTestingSuite) serve(t *testing.T, handler fiber.Handler) int {
	t.Helper()
	header, err := x402.EncodeBase64Json(&x402.PaymentPayload{
		X402Version: x402.Version,
		Accepted:    &x402.PaymentRequirements{Scheme: x402.SchemeExact, Network: "eip155:80002"},
	})
	assert.NoError(t, err)

	app := fiber.New()
	app.Post("/a2a", s.sut.Handle, handler)
	request := httptest.NewRequest(http.MethodPost, "/a2a", nil)
	request.Header.Set(middlewares.PaymentSignatureHeader, header)
	resp, err := app.Test(request)
	assert.NoError(t, err)
	return resp.StatusCode
}

func (s *WhenGatingAResponseTestingSuite) decide(outcome string) {
	decision := &models.ExternalPaymentReceiveAccessDecision{Outcome: outcome, Payer: gatePayer, Nonce: gateNonce}
	if outcome == models.PaymentReceiveAccessOutcomePayable {
		decision.Settlement = &models.ExternalPaymentReceiveSettlement{
			Requirements: x402.PaymentRequirements{
				Scheme:  x402.SchemeExact,
				Network: "eip155:80002",
				Amount:  "10000",
			},
			FacilitatorBaseUrl: "https://facilitator.test",
			Network:            "eip155:80002",
		}
		s.mockX402FacilitatorClient.EXPECT().
			Verify(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&x402.VerifyResponse{IsValid: true}, nil)
	}
	s.mockAuthorizeCallerAccess.EXPECT().
		Execute(gomock.Any(), gomock.Any()).
		Return(&responses.CallerAccessResponse{ExternalPaymentReceiveAccessDecision: decision}, nil)
}

func servedTurn(ctx fiber.Ctx) error {
	return ctx.SendString("answer")
}

func notBillable(ctx fiber.Ctx) error {
	ctx.Locals(middlewares.NotBillableLocal, true)
	return ctx.SendString(`{"jsonrpc":"2.0","id":1,"error":{"code":-32602}}`)
}

func failedTurn(ctx fiber.Ctx) error {
	return ctx.Status(fiber.StatusBadRequest).SendString("bad")
}

func TestWhenGatingAResponse(t *testing.T) {
	t.Parallel()

	t.Run("Given the access decision is unavailable", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer 502 without serving the turn", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			suite.mockAuthorizeCallerAccess.EXPECT().
				Execute(gomock.Any(), gomock.Any()).
				Return(nil, apperrors.NewUnavailableError(
					"access_decision_unavailable",
					"the access decision is unavailable",
					assert.AnError,
				))

			status := suite.serve(t, servedTurn)

			assert.Equal(t, http.StatusBadGateway, status)
		})
	})

	t.Run("Given a payable call that served a turn", func(t *testing.T) {
		t.Parallel()

		t.Run("Should settle and keep the nonce", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			suite.decide(models.PaymentReceiveAccessOutcomePayable)
			suite.mockX402FacilitatorClient.EXPECT().
				Settle(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&x402.SettleResponse{Success: true}, nil).
				Times(1)

			status := suite.serve(t, servedTurn)

			assert.Equal(t, http.StatusOK, status)
		})
	})

	t.Run("Given a payable call the handler flagged not billable", func(t *testing.T) {
		t.Parallel()

		t.Run("Should neither settle nor keep the nonce, and still answer", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			suite.decide(models.PaymentReceiveAccessOutcomePayable)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Release(gomock.Any(), gatePayer, gateNonce).
				Return(nil).
				Times(1)

			status := suite.serve(t, notBillable)

			assert.Equal(t, http.StatusOK, status)
		})
	})

	t.Run("Given a payable call whose turn failed with an error status", func(t *testing.T) {
		t.Parallel()

		t.Run("Should neither settle nor keep the nonce", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			suite.decide(models.PaymentReceiveAccessOutcomePayable)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Release(gomock.Any(), gatePayer, gateNonce).
				Return(nil).
				Times(1)

			status := suite.serve(t, failedTurn)

			assert.Equal(t, http.StatusBadRequest, status)
		})
	})

	t.Run("Given a free call the handler flagged not billable", func(t *testing.T) {
		t.Parallel()

		t.Run("Should release the nonce", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			suite.decide(models.PaymentReceiveAccessOutcomeFree)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Release(gomock.Any(), gatePayer, gateNonce).
				Return(nil).
				Times(1)

			suite.serve(t, notBillable)
		})
	})

	t.Run("Given a free call that served a turn", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep the nonce", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			suite.decide(models.PaymentReceiveAccessOutcomeFree)

			status := suite.serve(t, servedTurn)

			assert.Equal(t, http.StatusOK, status)
		})
	})
}
