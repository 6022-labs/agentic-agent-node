package use_cases_test

import (
	"context"
	"testing"
	"time"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	core_models "github.com/6022-labs/agentic-agent-node/src/gateway/core/models"
	core_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
	core_settings "github.com/6022-labs/agentic-agent-node/src/gateway/core/settings"
	identity_settings "github.com/6022-labs/agentic-agent-node/src/gateway/identity/settings"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	core_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/core_mocks/services_mocks/interfaces_mocks"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/payment_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

const (
	callerAccessRoute       = "/a2a"
	callerAccessToken       = "Bearer a-token"
	callerAccessSignInProof = "c2lnbi1pbg=="
	callerAccessSignInNonce = "siwx:0123456789abcdef0123456789abcdef"
)

type WhenAuthorizingCallerAccessTestingSuite struct {
	sut *use_cases.AuthorizeCallerAccess

	mockJwtCallerResolver          *core_mocks.MockCallerResolverInterface
	mockSignInWithXCallerResolver  *core_mocks.MockCallerResolverInterface
	mockSignInWithXChallenger      *core_mocks.MockSignInWithXChallengerInterface
	mockPaymentReceiveAccessClient *interfaces_mocks.MockPaymentReceiveAccessClientInterface
}

func WhenAuthorizingCallerAccessBeforeEach(t *testing.T) *WhenAuthorizingCallerAccessTestingSuite {
	mockController := gomock.NewController(t)

	mockJwtCallerResolver := core_mocks.NewMockCallerResolverInterface(mockController)
	mockJwtCallerResolver.EXPECT().Priority().Return(10).AnyTimes()
	mockSignInWithXCallerResolver := core_mocks.NewMockCallerResolverInterface(mockController)
	mockSignInWithXCallerResolver.EXPECT().Priority().Return(20).AnyTimes()
	mockSignInWithXChallenger := core_mocks.NewMockSignInWithXChallengerInterface(mockController)
	mockPaymentReceiveAccessClient := interfaces_mocks.NewMockPaymentReceiveAccessClientInterface(mockController)

	return &WhenAuthorizingCallerAccessTestingSuite{
		// Listed out of order, as a dig group may hand them over: Priority must decide.
		sut: use_cases.NewAuthorizeCallerAccess(use_cases.NewAuthorizeCallerAccessParams{
			CallerResolvers: []core_interfaces.CallerResolverInterface{
				mockSignInWithXCallerResolver,
				mockJwtCallerResolver,
			},
			SignInWithXChallenger:      mockSignInWithXChallenger,
			PaymentReceiveAccessClient: mockPaymentReceiveAccessClient,
			GatewaySettings:            &core_settings.GatewaySettings{PublicPrefix: "/api"},
			AgentIdentitySettings: &identity_settings.AgentIdentitySettings{
				RuntimeUrl: "https://agent.example.com",
			},
		}),
		mockJwtCallerResolver:          mockJwtCallerResolver,
		mockSignInWithXCallerResolver:  mockSignInWithXCallerResolver,
		mockSignInWithXChallenger:      mockSignInWithXChallenger,
		mockPaymentReceiveAccessClient: mockPaymentReceiveAccessClient,
	}
}

func callerCredentials(authorization string, signInWithX string) *core_interfaces.CallerCredentials {
	return &core_interfaces.CallerCredentials{
		RoutePath:     callerAccessRoute,
		Authorization: authorization,
		SignInWithX:   signInWithX,
	}
}

func paymentRequiredDecision() *models.ExternalPaymentReceiveAccessDecision {
	return &models.ExternalPaymentReceiveAccessDecision{
		Outcome: models.PaymentReceiveAccessOutcomePaymentRequired,
		Accepts: []x402.PaymentRequirements{},
	}
}

func TestWhenAuthorizingCallerAccess(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("Given an invalid request", func(t *testing.T) {
		t.Parallel()

		request := &requests.AuthorizeCallerAccessRequest{RoutePath: "a2a"}

		t.Run("Should return a ValidationError", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)

			response, err := suite.sut.Execute(ctx, request)

			assert.Nil(t, response)
			var validationError *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "routePath", validationError.Field)
		})
	})

	t.Run("Given a caller the JWT resolver proves", func(t *testing.T) {
		t.Parallel()

		owner := common_tests.RandomEthAddress().Hex()
		request := &requests.AuthorizeCallerAccessRequest{
			RoutePath:     callerAccessRoute,
			Authorization: callerAccessToken,
			SignInWithX:   callerAccessSignInProof,
		}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockJwtCallerResolver.EXPECT().
				Resolve(callerCredentials(callerAccessToken, callerAccessSignInProof)).
				Return(&core_interfaces.ResolvedCaller{Address: owner}, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, &models.ExternalPaymentReceiveAccessCredentials{Address: owner}).
				Return(&models.ExternalPaymentReceiveAccessDecision{Outcome: models.PaymentReceiveAccessOutcomeFree}, nil).
				Times(1)
		}

		// The Authorize expectation in initSuite is the assertion; the sign-in-with-x resolver expects no call.
		t.Run("Should send the JWT's address without asking the sign-in-with-x resolver", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
		})
	})

	t.Run("Given a caller the sign-in-with-x resolver proves", func(t *testing.T) {
		t.Parallel()

		signer := common_tests.RandomEthAddress().Hex()
		expiresAt := time.Now().Add(5 * time.Minute).Truncate(time.Second)
		proof := &core_models.CallerAddressProof{Nonce: callerAccessSignInNonce, ExpiresAt: expiresAt}
		request := &requests.AuthorizeCallerAccessRequest{
			RoutePath:        callerAccessRoute,
			PaymentSignature: "a-payment",
			SignInWithX:      callerAccessSignInProof,
		}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockJwtCallerResolver.EXPECT().
				Resolve(callerCredentials("", callerAccessSignInProof)).
				Return(nil, nil)
			suite.mockSignInWithXCallerResolver.EXPECT().
				Resolve(callerCredentials("", callerAccessSignInProof)).
				Return(&core_interfaces.ResolvedCaller{Address: signer, Proof: proof}, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, &models.ExternalPaymentReceiveAccessCredentials{
					Address: signer,
					AddressProof: &models.ExternalPaymentReceiveAddressProof{
						Nonce:     callerAccessSignInNonce,
						ExpiresAt: expiresAt,
					},
					PaymentSignature: "a-payment",
				}).
				Return(&models.ExternalPaymentReceiveAccessDecision{
					Outcome: models.PaymentReceiveAccessOutcomeFree,
					Payer:   signer,
					Nonce:   callerAccessSignInNonce,
				}, nil).
				Times(1)
		}

		// The Authorize expectation in initSuite is the assertion.
		t.Run("Should send the signer with the proof to claim", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
		})
	})

	t.Run("Given a JWT the JWT resolver refuses and a caller the sign-in-with-x resolver proves", func(t *testing.T) {
		t.Parallel()

		signer := common_tests.RandomEthAddress().Hex()
		request := &requests.AuthorizeCallerAccessRequest{
			RoutePath:     callerAccessRoute,
			Authorization: callerAccessToken,
			SignInWithX:   callerAccessSignInProof,
		}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockJwtCallerResolver.EXPECT().
				Resolve(gomock.Any()).
				Return(nil, apperrors.NewUnauthorizedError("invalid_token", "the bearer token is invalid"))
			suite.mockSignInWithXCallerResolver.EXPECT().
				Resolve(gomock.Any()).
				Return(&core_interfaces.ResolvedCaller{Address: signer}, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, &models.ExternalPaymentReceiveAccessCredentials{Address: signer}).
				Return(paymentRequiredDecision(), nil).
				Times(1)
			suite.mockSignInWithXChallenger.EXPECT().Challenge(ctx, callerAccessRoute).Return(nil, nil)
		}

		t.Run("Should send the signer and drop the refusal code", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
			assert.Empty(t, response.ErrorCode)
		})
	})

	t.Run("Given a sign-in-with-x proof the sign-in-with-x resolver refuses", func(t *testing.T) {
		t.Parallel()

		request := &requests.AuthorizeCallerAccessRequest{
			RoutePath:   callerAccessRoute,
			SignInWithX: callerAccessSignInProof,
		}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockJwtCallerResolver.EXPECT().Resolve(gomock.Any()).Return(nil, nil)
			suite.mockSignInWithXCallerResolver.EXPECT().
				Resolve(gomock.Any()).
				Return(nil, apperrors.NewUnauthorizedError("invalid_siwx_expired", "the proof has expired"))
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, &models.ExternalPaymentReceiveAccessCredentials{}).
				Return(paymentRequiredDecision(), nil).
				Times(1)
			suite.mockSignInWithXChallenger.EXPECT().Challenge(ctx, callerAccessRoute).Return(nil, nil)
		}

		// A 402 rather than a 401, so the caller can still pay.
		t.Run("Should require payment with the proof's refusal code", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
			assert.Equal(t, models.PaymentReceiveAccessOutcomePaymentRequired, response.Outcome)
			assert.Equal(t, "invalid_siwx_expired", response.ErrorCode)
		})
	})

	t.Run("Given a refused sign-in-with-x proof and a refused payment signature", func(t *testing.T) {
		t.Parallel()

		request := &requests.AuthorizeCallerAccessRequest{
			RoutePath:        callerAccessRoute,
			PaymentSignature: "a-payment",
			SignInWithX:      callerAccessSignInProof,
		}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockJwtCallerResolver.EXPECT().Resolve(gomock.Any()).Return(nil, nil)
			suite.mockSignInWithXCallerResolver.EXPECT().
				Resolve(gomock.Any()).
				Return(nil, apperrors.NewUnauthorizedError("invalid_siwx_expired", "the proof has expired"))
			decision := paymentRequiredDecision()
			decision.ErrorCode = "authorization_expired"
			suite.mockPaymentReceiveAccessClient.EXPECT().Authorize(ctx, gomock.Any()).Return(decision, nil)
			suite.mockSignInWithXChallenger.EXPECT().Challenge(ctx, callerAccessRoute).Return(nil, nil)
		}

		t.Run("Should keep the runtime's refusal code", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
			assert.Equal(t, "authorization_expired", response.ErrorCode)
		})
	})

	t.Run("Given a resolver that fails unexpectedly", func(t *testing.T) {
		t.Parallel()

		request := &requests.AuthorizeCallerAccessRequest{RoutePath: callerAccessRoute}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockJwtCallerResolver.EXPECT().
				Resolve(gomock.Any()).
				Return(nil, apperrors.NewInternalError("boom", assert.AnError))
		}

		t.Run("Should return the error rather than refuse", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request)

			assert.Nil(t, response)
			var internalError *apperrors.InternalError
			assert.ErrorAs(t, err, &internalError)
			assert.Equal(t, "boom", internalError.Code)
		})
	})

	t.Run("Given no resolver proves the caller", func(t *testing.T) {
		t.Parallel()

		request := &requests.AuthorizeCallerAccessRequest{
			RoutePath:        callerAccessRoute,
			PaymentSignature: "a-payment",
		}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockJwtCallerResolver.EXPECT().Resolve(gomock.Any()).Return(nil, nil)
			suite.mockSignInWithXCallerResolver.EXPECT().Resolve(gomock.Any()).Return(nil, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, &models.ExternalPaymentReceiveAccessCredentials{PaymentSignature: "a-payment"}).
				Return(paymentRequiredDecision(), nil).
				Times(1)
			suite.mockSignInWithXChallenger.EXPECT().Challenge(ctx, callerAccessRoute).Return(nil, nil)
		}

		// The Authorize expectation in initSuite is the assertion.
		t.Run("Should send no address", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		request := &requests.AuthorizeCallerAccessRequest{RoutePath: callerAccessRoute}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockJwtCallerResolver.EXPECT().Resolve(gomock.Any()).Return(nil, nil)
			suite.mockSignInWithXCallerResolver.EXPECT().Resolve(gomock.Any()).Return(nil, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, gomock.Any()).
				Return(nil, apperrors.NewInternalError("schema detail", assert.AnError))
		}

		t.Run("Should return an UnavailableError hiding the runtime's text", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request)

			assert.Nil(t, response)
			var unavailableError *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableError)
			assert.Equal(t, "access_decision_unavailable", unavailableError.Code)
		})
	})

	t.Run("Given the runtime cannot reach the payment facilitator", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockJwtCallerResolver.EXPECT().Resolve(gomock.Any()).Return(nil, nil)
			suite.mockSignInWithXCallerResolver.EXPECT().Resolve(gomock.Any()).Return(nil, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, gomock.Any()).
				Return(nil, apperrors.NewUnavailableError(
					apperrors.FacilitatorUnavailableCode,
					"the payment facilitator is unavailable",
					assert.AnError,
				))
		}

		t.Run("Should return the UnavailableError facilitator_unavailable unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)
			request := &requests.AuthorizeCallerAccessRequest{RoutePath: callerAccessRoute}

			response, err := suite.sut.Execute(ctx, request)

			assert.Nil(t, response)
			var unavailableError *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableError)
			assert.Equal(t, apperrors.FacilitatorUnavailableCode, unavailableError.Code)
		})
	})

	t.Run("Given the runtime grants access", func(t *testing.T) {
		t.Parallel()

		request := &requests.AuthorizeCallerAccessRequest{RoutePath: callerAccessRoute}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockJwtCallerResolver.EXPECT().Resolve(gomock.Any()).Return(nil, nil)
			suite.mockSignInWithXCallerResolver.EXPECT().Resolve(gomock.Any()).Return(nil, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, gomock.Any()).
				Return(&models.ExternalPaymentReceiveAccessDecision{Outcome: models.PaymentReceiveAccessOutcomeFree}, nil)
		}

		t.Run("Should offer no sign-in challenge", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
			assert.Nil(t, response.SignInWithX)
		})
	})

	t.Run("Given the runtime requires payment and issuing a challenge fails", func(t *testing.T) {
		t.Parallel()

		request := &requests.AuthorizeCallerAccessRequest{RoutePath: callerAccessRoute}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockJwtCallerResolver.EXPECT().Resolve(gomock.Any()).Return(nil, nil)
			suite.mockSignInWithXCallerResolver.EXPECT().Resolve(gomock.Any()).Return(nil, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, gomock.Any()).
				Return(paymentRequiredDecision(), nil)
			suite.mockSignInWithXChallenger.EXPECT().
				Challenge(ctx, callerAccessRoute).
				Return(nil, assert.AnError)
		}

		// The challenge is optional: the caller can still pay.
		t.Run("Should require payment without a sign-in challenge", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
			assert.Equal(t, models.PaymentReceiveAccessOutcomePaymentRequired, response.Outcome)
			assert.Nil(t, response.SignInWithX)
		})
	})

	t.Run("Given the runtime requires payment", func(t *testing.T) {
		t.Parallel()

		// Each case builds its own request: validation trims it in place.
		newRequest := func() *requests.AuthorizeCallerAccessRequest {
			return &requests.AuthorizeCallerAccessRequest{RoutePath: callerAccessRoute}
		}
		challenge := &x402.SignInWithXChallenge{Info: x402.SignInWithXInfo{Nonce: "0123456789abcdef"}}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockJwtCallerResolver.EXPECT().Resolve(gomock.Any()).Return(nil, nil)
			suite.mockSignInWithXCallerResolver.EXPECT().Resolve(gomock.Any()).Return(nil, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, gomock.Any()).
				Return(paymentRequiredDecision(), nil)
			suite.mockSignInWithXChallenger.EXPECT().
				Challenge(ctx, callerAccessRoute).
				Return(challenge, nil).
				Times(1)
		}

		t.Run("Should offer a sign-in challenge for the route", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, newRequest())

			assert.NoError(t, err)
			assert.Equal(t, challenge, response.SignInWithX)
		})

		t.Run("Should name the route's public URL as the resource", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, newRequest())

			assert.NoError(t, err)
			assert.Equal(t, "https://agent.example.com/api/a2a", response.ResourceUrl)
		})
	})
}
