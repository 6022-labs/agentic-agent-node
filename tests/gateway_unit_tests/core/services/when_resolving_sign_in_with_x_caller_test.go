package services_test

import (
	"testing"
	"time"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/services"
	core_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/core_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

const (
	siwxProofHeader = "c2lnbi1pbg=="
	siwxProofNonce  = "0123456789abcdef0123456789abcdef"
)

type WhenResolvingSignInWithXCallerTestingSuite struct {
	sut *services.SignInWithXCallerResolver

	mockSignInWithXVerifier *interfaces_mocks.MockSignInWithXVerifierInterface
}

func WhenResolvingSignInWithXCallerBeforeEach(t *testing.T) *WhenResolvingSignInWithXCallerTestingSuite {
	mockController := gomock.NewController(t)

	mockSignInWithXVerifier := interfaces_mocks.NewMockSignInWithXVerifierInterface(mockController)

	return &WhenResolvingSignInWithXCallerTestingSuite{
		sut:                     services.NewSignInWithXCallerResolver(mockSignInWithXVerifier),
		mockSignInWithXVerifier: mockSignInWithXVerifier,
	}
}

func TestWhenResolvingSignInWithXCaller(t *testing.T) {
	t.Parallel()

	t.Run("Given no sign-in-with-x proof", func(t *testing.T) {
		t.Parallel()

		credentials := &core_interfaces.CallerCredentials{RoutePath: siwxRoutePath, Authorization: "Bearer a-token"}

		t.Run("Should resolve no caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingSignInWithXCallerBeforeEach(t)

			caller, err := suite.sut.Resolve(credentials)

			assert.NoError(t, err)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given a sign-in-with-x proof the verifier refuses", func(t *testing.T) {
		t.Parallel()

		credentials := &core_interfaces.CallerCredentials{RoutePath: siwxRoutePath, SignInWithX: siwxProofHeader}

		initSuite := func(suite *WhenResolvingSignInWithXCallerTestingSuite) {
			suite.mockSignInWithXVerifier.EXPECT().
				Verify(siwxRoutePath, siwxProofHeader).
				Return(nil, apperrors.NewUnauthorizedError("invalid_siwx_expired", "the proof has expired"))
		}

		t.Run("Should return the verifier's UnauthorizedError", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingSignInWithXCallerBeforeEach(t)
			initSuite(suite)

			caller, err := suite.sut.Resolve(credentials)

			assert.Nil(t, caller)
			var unauthorizedError *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedError)
			assert.Equal(t, "invalid_siwx_expired", unauthorizedError.Code)
		})
	})

	t.Run("Given a sign-in-with-x proof that verifies", func(t *testing.T) {
		t.Parallel()

		signer := common_tests.RandomEthAddress().Hex()
		expiresAt := time.Now().Add(5 * time.Minute).Truncate(time.Second)
		credentials := &core_interfaces.CallerCredentials{RoutePath: siwxRoutePath, SignInWithX: siwxProofHeader}

		initSuite := func(suite *WhenResolvingSignInWithXCallerTestingSuite) {
			suite.mockSignInWithXVerifier.EXPECT().
				Verify(siwxRoutePath, siwxProofHeader).
				Return(&core_interfaces.SignInWithXIdentity{
					Address:   signer,
					Nonce:     siwxProofNonce,
					ExpiresAt: expiresAt,
				}, nil)
		}

		// The prefix keeps the proof's nonce apart from the decimal nonces payment signatures claim.
		t.Run("Should resolve the signer with its siwx-prefixed nonce and expiry", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingSignInWithXCallerBeforeEach(t)
			initSuite(suite)

			caller, err := suite.sut.Resolve(credentials)

			assert.NoError(t, err)
			assert.Equal(t, &core_interfaces.ResolvedCaller{
				Address: signer,
				Proof: &models.CallerAddressProof{
					Nonce:     "siwx:" + siwxProofNonce,
					ExpiresAt: expiresAt,
				},
			}, caller)
		})
	})
}
