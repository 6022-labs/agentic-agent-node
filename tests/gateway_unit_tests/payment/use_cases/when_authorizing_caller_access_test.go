package use_cases_test

import (
	"context"
	"testing"
	"time"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	core_models "github.com/6022-labs/agentic-agent-node/src/gateway/core/models"
	core_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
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
	callerAccessToken            = "Bearer a-token"
	callerAccessPaymentSignature = "a-payment"
)

type WhenAuthorizingCallerAccessTestingSuite struct {
	sut *use_cases.AuthorizeCallerAccess

	mockFirstCallerResolver        *core_mocks.MockCallerResolverInterface
	mockSecondCallerResolver       *core_mocks.MockCallerResolverInterface
	mockPaymentReceiveAccessClient *interfaces_mocks.MockPaymentReceiveAccessClientInterface
}

func WhenAuthorizingCallerAccessBeforeEach(t *testing.T) *WhenAuthorizingCallerAccessTestingSuite {
	mockController := gomock.NewController(t)

	mockFirstCallerResolver := core_mocks.NewMockCallerResolverInterface(mockController)
	mockFirstCallerResolver.EXPECT().Priority().Return(10).AnyTimes()
	mockSecondCallerResolver := core_mocks.NewMockCallerResolverInterface(mockController)
	mockSecondCallerResolver.EXPECT().Priority().Return(20).AnyTimes()
	mockPaymentReceiveAccessClient := interfaces_mocks.NewMockPaymentReceiveAccessClientInterface(mockController)

	return &WhenAuthorizingCallerAccessTestingSuite{
		// Listed out of order, as a dig group may hand them over: Priority must decide.
		sut: use_cases.NewAuthorizeCallerAccess(use_cases.NewAuthorizeCallerAccessParams{
			CallerResolvers: []core_interfaces.CallerResolverInterface{
				mockSecondCallerResolver,
				mockFirstCallerResolver,
			},
			PaymentReceiveAccessClient: mockPaymentReceiveAccessClient,
		}),
		mockFirstCallerResolver:        mockFirstCallerResolver,
		mockSecondCallerResolver:       mockSecondCallerResolver,
		mockPaymentReceiveAccessClient: mockPaymentReceiveAccessClient,
	}
}

func TestWhenAuthorizingCallerAccess(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	credentials := &core_interfaces.CallerCredentials{Authorization: callerAccessToken}

	t.Run("Given a resolver that fails unexpectedly", func(t *testing.T) {
		t.Parallel()

		request := &requests.AuthorizeCallerAccessRequest{Authorization: callerAccessToken}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockFirstCallerResolver.EXPECT().
				Resolve(credentials).
				Return(nil, apperrors.NewInternalError("boom", assert.AnError))
		}

		t.Run("Should return the resolver's error", func(t *testing.T) {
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

	t.Run("Given a caller the first resolver proves", func(t *testing.T) {
		t.Parallel()

		owner := common_tests.RandomEthAddress().Hex()
		request := &requests.AuthorizeCallerAccessRequest{
			Authorization:    callerAccessToken,
			PaymentSignature: callerAccessPaymentSignature,
		}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockFirstCallerResolver.EXPECT().
				Resolve(credentials).
				Return(&core_interfaces.ResolvedCaller{Address: owner}, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, &models.ExternalPaymentReceiveAccessCredentials{
					Address:          owner,
					PaymentSignature: callerAccessPaymentSignature,
				}).
				Return(&models.ExternalPaymentReceiveAccessDecision{Outcome: models.PaymentReceiveAccessOutcomeFree}, nil).
				Times(1)
		}

		// The Authorize expectation in initSuite is the assertion; the second resolver expects no call.
		t.Run("Should send its address without asking the second resolver", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
		})
	})

	t.Run("Given a caller only the second resolver proves", func(t *testing.T) {
		t.Parallel()

		signer := common_tests.RandomEthAddress().Hex()
		request := &requests.AuthorizeCallerAccessRequest{Authorization: callerAccessToken}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockFirstCallerResolver.EXPECT().Resolve(credentials).Return(nil, nil)
			suite.mockSecondCallerResolver.EXPECT().
				Resolve(credentials).
				Return(&core_interfaces.ResolvedCaller{Address: signer}, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, &models.ExternalPaymentReceiveAccessCredentials{Address: signer}).
				Return(&models.ExternalPaymentReceiveAccessDecision{Outcome: models.PaymentReceiveAccessOutcomeFree}, nil).
				Times(1)
		}

		// The Authorize expectation in initSuite is the assertion.
		t.Run("Should send the second resolver's address", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
		})
	})

	t.Run("Given a caller a resolver proves with a single-use proof", func(t *testing.T) {
		t.Parallel()

		signer := common_tests.RandomEthAddress().Hex()
		expiresAt := time.Now().Add(time.Minute).Truncate(time.Second)
		request := &requests.AuthorizeCallerAccessRequest{Authorization: callerAccessToken}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockFirstCallerResolver.EXPECT().
				Resolve(credentials).
				Return(&core_interfaces.ResolvedCaller{
					Address: signer,
					Proof: &core_models.CallerAddressProof{
						Nonce:     "proof:0123456789abcdef0123456789abcdef",
						ExpiresAt: expiresAt,
					},
				}, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, &models.ExternalPaymentReceiveAccessCredentials{
					Address: signer,
					AddressProof: &models.ExternalPaymentReceiveAddressProof{
						Nonce:     "proof:0123456789abcdef0123456789abcdef",
						ExpiresAt: expiresAt,
					},
				}).
				Return(&models.ExternalPaymentReceiveAccessDecision{Outcome: models.PaymentReceiveAccessOutcomeFree}, nil).
				Times(1)
		}

		// The Authorize expectation in initSuite is the assertion.
		t.Run("Should send its address with the proof", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
		})
	})

	t.Run("Given no resolver proves the caller", func(t *testing.T) {
		t.Parallel()

		request := &requests.AuthorizeCallerAccessRequest{
			Authorization:    callerAccessToken,
			PaymentSignature: callerAccessPaymentSignature,
		}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockFirstCallerResolver.EXPECT().Resolve(credentials).Return(nil, nil)
			suite.mockSecondCallerResolver.EXPECT().Resolve(credentials).Return(nil, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, &models.ExternalPaymentReceiveAccessCredentials{
					PaymentSignature: callerAccessPaymentSignature,
				}).
				Return(&models.ExternalPaymentReceiveAccessDecision{
					Outcome: models.PaymentReceiveAccessOutcomePaymentRequired,
				}, nil).
				Times(1)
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

		request := &requests.AuthorizeCallerAccessRequest{Authorization: callerAccessToken}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockFirstCallerResolver.EXPECT().Resolve(credentials).Return(nil, nil)
			suite.mockSecondCallerResolver.EXPECT().Resolve(credentials).Return(nil, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, &models.ExternalPaymentReceiveAccessCredentials{}).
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

	t.Run("Given the runtime decides", func(t *testing.T) {
		t.Parallel()

		payer := common_tests.RandomEthAddress().Hex()
		request := &requests.AuthorizeCallerAccessRequest{Authorization: callerAccessToken}
		decision := &models.ExternalPaymentReceiveAccessDecision{
			Outcome: models.PaymentReceiveAccessOutcomeFree,
			Payer:   payer,
			Nonce:   "42",
		}

		initSuite := func(suite *WhenAuthorizingCallerAccessTestingSuite) {
			suite.mockFirstCallerResolver.EXPECT().
				Resolve(credentials).
				Return(&core_interfaces.ResolvedCaller{Address: payer}, nil)
			suite.mockPaymentReceiveAccessClient.EXPECT().
				Authorize(ctx, &models.ExternalPaymentReceiveAccessCredentials{Address: payer}).
				Return(decision, nil)
		}

		t.Run("Should return the runtime's decision", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingCallerAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
			assert.Same(t, decision, response.ExternalPaymentReceiveAccessDecision)
		})
	})
}
