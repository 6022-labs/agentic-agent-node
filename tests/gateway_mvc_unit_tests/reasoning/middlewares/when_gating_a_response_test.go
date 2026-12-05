package middlewares_test

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mvc/reasoning/middlewares"
	payment_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/payment_mocks/services_mocks/interfaces_mocks"
	use_cases_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/payment_mocks/use_cases_mocks"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

const (
	gatePayer       = "0x70997970C51812dc3A010C7d01b50e0d17dc79C8"
	gateNonce       = "42"
	gateSignInProof = "c2lnbi1pbg=="
)

var (
	gatePayment = &models.ExternalPaymentReceivePayment{
		Method:       "x402",
		Payload:      json.RawMessage(`{"x402Version":2}`),
		Requirements: json.RawMessage(`{"network":"eip155:80002","amount":"10000"}`),
	}
	gateReceipt = json.RawMessage(`{"success":true,"transaction":"0xtxhash","network":"eip155:80002"}`)
)

type WhenGatingAResponseTestingSuite struct {
	sut *middlewares.ResponseAccessGateMiddleware

	mockAuthorizeCallerAccess      *use_cases_mocks.MockAuthorizeCallerAccessInterface
	mockPaymentReceiveAccessClient *payment_mocks.MockPaymentReceiveAccessClientInterface
}

func WhenGatingAResponseBeforeEach(t *testing.T) *WhenGatingAResponseTestingSuite {
	mockController := gomock.NewController(t)

	mockAuthorizeCallerAccess := use_cases_mocks.NewMockAuthorizeCallerAccessInterface(mockController)
	mockPaymentReceiveAccessClient := payment_mocks.NewMockPaymentReceiveAccessClientInterface(mockController)

	sut := middlewares.NewResponseAccessGateMiddleware(
		zap.NewNop(),
		mockAuthorizeCallerAccess,
		mockPaymentReceiveAccessClient,
		mvc.NewErrorWriter(zap.NewNop()),
	)

	return &WhenGatingAResponseTestingSuite{
		sut:                            sut,
		mockAuthorizeCallerAccess:      mockAuthorizeCallerAccess,
		mockPaymentReceiveAccessClient: mockPaymentReceiveAccessClient,
	}
}

// serve runs one request through the gate in front of handler and returns the status.
func (s *WhenGatingAResponseTestingSuite) serve(t *testing.T, handler fiber.Handler) int {
	t.Helper()
	return s.serveResponse(t, handler).StatusCode
}

func (s *WhenGatingAResponseTestingSuite) serveResponse(t *testing.T, handler fiber.Handler) *http.Response {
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
	request.Header.Set(x402.SignInWithXHeader, gateSignInProof)
	resp, err := app.Test(request)
	assert.NoError(t, err)
	return resp
}

func (s *WhenGatingAResponseTestingSuite) decide(outcome string) {
	decision := &models.ExternalPaymentReceiveAccessDecision{Outcome: outcome, Payer: gatePayer, Nonce: gateNonce}
	if outcome == models.PaymentReceiveAccessOutcomePayable {
		decision.Payment = gatePayment
	}
	s.mockAuthorizeCallerAccess.EXPECT().
		Execute(gomock.Any(), gomock.Any()).
		Return(&responses.CallerAccessResponse{ExternalPaymentReceiveAccessDecision: decision}, nil)
}

func servedTurn(ctx fiber.Ctx) error {
	return ctx.SendString("answer")
}

func settledTurn(ctx fiber.Ctx) error {
	ctx.Locals(middlewares.PaymentReceiptLocal, gateReceipt)
	return ctx.SendString("answer")
}

func unsettledTurn(ctx fiber.Ctx) error {
	refusal := apperrors.NewPaymentRequiredError("settlement_failed", "the payment could not be settled", nil)
	ctx.Locals(middlewares.PaymentRequiredLocal, refusal)
	return mvc.NewErrorWriter(zap.NewNop()).Write(ctx, refusal)
}

func expiredTurn(ctx fiber.Ctx) error {
	refusal := apperrors.NewPaymentRequiredError("payment_authorization_expired", "the authorization expired", nil)
	ctx.Locals(middlewares.PaymentRequiredLocal, refusal)
	return mvc.NewErrorWriter(zap.NewNop()).Write(ctx, refusal)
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

	t.Run("Given a payable call whose decision carries no payment", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGatingAResponseTestingSuite) {
			suite.mockAuthorizeCallerAccess.EXPECT().
				Execute(gomock.Any(), gomock.Any()).
				Return(&responses.CallerAccessResponse{
					ExternalPaymentReceiveAccessDecision: &models.ExternalPaymentReceiveAccessDecision{
						Outcome: models.PaymentReceiveAccessOutcomePayable,
						Payer:   gatePayer,
						Nonce:   gateNonce,
					},
				}, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().Release(gomock.Any(), gatePayer, gateNonce).Return(nil)
		}

		t.Run("Should answer 502 without running the handler", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			initSuite(suite)

			status := suite.serve(t, func(fiber.Ctx) error {
				t.Error("the handler ran")
				return nil
			})

			assert.Equal(t, http.StatusBadGateway, status)
		})
	})

	t.Run("Given a payable call", func(t *testing.T) {
		t.Parallel()

		t.Run("Should hand the payer and the verified payment to the handler", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			suite.decide(models.PaymentReceiveAccessOutcomePayable)

			status := suite.serve(t, func(ctx fiber.Ctx) error {
				callerId, _ := helpers.CallerIdFromContext(ctx.Context())
				payment := ctx.Locals(middlewares.VerifiedPaymentLocal)
				assert.Equal(t, strings.ToLower(gatePayer), callerId)
				assert.Equal(t, gatePayment, payment)
				return ctx.SendString("answer")
			})

			assert.Equal(t, http.StatusOK, status)
		})
	})

	t.Run("Given a payable call whose payment the runtime settled", func(t *testing.T) {
		t.Parallel()

		// No Release expectation: releasing the nonce would fail the mock.
		t.Run("Should answer and keep the nonce", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			suite.decide(models.PaymentReceiveAccessOutcomePayable)

			status := suite.serve(t, settledTurn)

			assert.Equal(t, http.StatusOK, status)
		})

		t.Run("Should send the runtime's receipt in PAYMENT-RESPONSE", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			suite.decide(models.PaymentReceiveAccessOutcomePayable)

			resp := suite.serveResponse(t, settledTurn)

			decoded, err := base64.StdEncoding.DecodeString(resp.Header.Get(middlewares.PaymentResponseHeader))
			assert.NoError(t, err)
			assert.JSONEq(t, string(gateReceipt), string(decoded))
		})
	})

	t.Run("Given a payable call whose payment the runtime could not settle", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGatingAResponseTestingSuite) {
			suite.decide(models.PaymentReceiveAccessOutcomePayable)
		}

		t.Run("Should answer the x402 402 naming settlement_failed", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			initSuite(suite)

			resp := suite.serveResponse(t, unsettledTurn)

			assert.Equal(t, http.StatusPaymentRequired, resp.StatusCode)
			body, err := io.ReadAll(resp.Body)
			assert.NoError(t, err)
			var paymentRequired x402.PaymentRequired
			assert.NoError(t, json.Unmarshal(body, &paymentRequired))
			assert.Equal(t, "settlement_failed", paymentRequired.Error)
			assert.Equal(t, x402.Version, paymentRequired.X402Version)
		})

		t.Run("Should advertise the requirements in PAYMENT-REQUIRED", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			initSuite(suite)

			resp := suite.serveResponse(t, unsettledTurn)

			assert.NotEmpty(t, resp.Header.Get(middlewares.PaymentRequiredHeader))
		})

		// No Release expectation: the turn ran, so a replay of the signature must stay refused.
		t.Run("Should keep the nonce", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			initSuite(suite)

			suite.serve(t, unsettledTurn)
		})
	})

	t.Run("Given a payable call whose authorization the runtime found expired before the turn", func(t *testing.T) {
		t.Parallel()

		t.Run("Should release the nonce and answer the x402 402", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			suite.decide(models.PaymentReceiveAccessOutcomePayable)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Release(gomock.Any(), gatePayer, gateNonce).
				Return(nil).
				Times(1)

			status := suite.serve(t, expiredTurn)

			assert.Equal(t, http.StatusPaymentRequired, status)
		})
	})

	t.Run("Given a payable call the handler flagged not billable", func(t *testing.T) {
		t.Parallel()

		t.Run("Should release the nonce and still answer", func(t *testing.T) {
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

		t.Run("Should release the nonce", func(t *testing.T) {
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

	t.Run("Given any call", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGatingAResponseTestingSuite) {
			suite.mockAuthorizeCallerAccess.EXPECT().
				Execute(gomock.Any(), gomock.Cond(func(request *requests.AuthorizeCallerAccessRequest) bool {
					return request.RoutePath == "/a2a" && request.SignInWithX == gateSignInProof &&
						len(request.PaymentSignature) != 0
				})).
				Return(&responses.CallerAccessResponse{
					ExternalPaymentReceiveAccessDecision: &models.ExternalPaymentReceiveAccessDecision{
						Outcome: models.PaymentReceiveAccessOutcomeFree,
						Payer:   gatePayer,
					},
				}, nil).
				Times(1)
		}

		// The Execute expectation in initSuite is the assertion.
		t.Run("Should hand the route and every credential header to the use case", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			initSuite(suite)

			status := suite.serve(t, servedTurn)

			assert.Equal(t, http.StatusOK, status)
		})
	})

	t.Run("Given the access decision fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGatingAResponseTestingSuite) {
			suite.mockAuthorizeCallerAccess.EXPECT().
				Execute(gomock.Any(), gomock.Any()).
				Return(nil, apperrors.NewUnavailableError("access_decision_unavailable", "down", nil))
		}

		t.Run("Should answer 502", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			initSuite(suite)

			status := suite.serve(t, servedTurn)

			assert.Equal(t, http.StatusBadGateway, status)
		})
	})

	t.Run("Given a refusal offering sign-in-with-x", func(t *testing.T) {
		t.Parallel()

		challenge := &x402.SignInWithXChallenge{
			Info: x402.SignInWithXInfo{
				Domain: "agent.example.com",
				Nonce:  "0123456789abcdef0123456789abcdef",
			},
			SupportedChains: []x402.SignInWithXChain{{ChainId: "eip155:8453", Type: x402.SignInWithXTypeEip191}},
		}

		initSuite := func(suite *WhenGatingAResponseTestingSuite) {
			suite.mockAuthorizeCallerAccess.EXPECT().
				Execute(gomock.Any(), gomock.Any()).
				Return(&responses.CallerAccessResponse{
					ExternalPaymentReceiveAccessDecision: &models.ExternalPaymentReceiveAccessDecision{
						Outcome: models.PaymentReceiveAccessOutcomePaymentRequired,
					},
					SignInWithX: challenge,
					ResourceUrl: "https://agent.example.com/api/responses",
				}, nil)
		}

		t.Run("Should offer the challenge in the body's extensions", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			initSuite(suite)

			resp := suite.serveResponse(t, servedTurn)

			assert.Equal(t, http.StatusPaymentRequired, resp.StatusCode)
			body, err := io.ReadAll(resp.Body)
			assert.NoError(t, err)
			var paymentRequired x402.PaymentRequired
			assert.NoError(t, json.Unmarshal(body, &paymentRequired))
			assert.Equal(t, challenge, paymentRequired.SignInWithX())
		})

		t.Run("Should name the use case's resource URL", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			initSuite(suite)

			resp := suite.serveResponse(t, servedTurn)

			body, err := io.ReadAll(resp.Body)
			assert.NoError(t, err)
			var paymentRequired x402.PaymentRequired
			assert.NoError(t, json.Unmarshal(body, &paymentRequired))
			assert.Equal(t, "https://agent.example.com/api/responses", paymentRequired.Resource.Url)
		})

		t.Run("Should offer the challenge in the PAYMENT-REQUIRED header's extensions", func(t *testing.T) {
			t.Parallel()

			suite := WhenGatingAResponseBeforeEach(t)
			initSuite(suite)

			resp := suite.serveResponse(t, servedTurn)

			decoded, err := base64.StdEncoding.DecodeString(resp.Header.Get(middlewares.PaymentRequiredHeader))
			assert.NoError(t, err)
			var paymentRequired x402.PaymentRequired
			assert.NoError(t, json.Unmarshal(decoded, &paymentRequired))
			assert.Equal(t, challenge, paymentRequired.SignInWithX())
		})
	})
}
