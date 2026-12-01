package services_test

import (
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/services"
	core_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	core_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/core_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenResolvingJwtCallerTestingSuite struct {
	sut *services.JwtCallerResolver

	mockJwtValidator *core_mocks.MockJwtValidatorInterface
}

func WhenResolvingJwtCallerBeforeEach(t *testing.T) *WhenResolvingJwtCallerTestingSuite {
	mockController := gomock.NewController(t)

	mockJwtValidator := core_mocks.NewMockJwtValidatorInterface(mockController)

	return &WhenResolvingJwtCallerTestingSuite{
		sut:              services.NewJwtCallerResolver(mockJwtValidator),
		mockJwtValidator: mockJwtValidator,
	}
}

func TestWhenResolvingJwtCaller(t *testing.T) {
	t.Parallel()

	t.Run("Given no authorization", func(t *testing.T) {
		t.Parallel()

		credentials := &core_interfaces.CallerCredentials{RoutePath: siwxRoutePath}

		t.Run("Should resolve no caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingJwtCallerBeforeEach(t)

			caller, err := suite.sut.Resolve(credentials)

			assert.NoError(t, err)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given an authorization that is not a bearer token", func(t *testing.T) {
		t.Parallel()

		credentials := &core_interfaces.CallerCredentials{RoutePath: siwxRoutePath, Authorization: "Basic abc"}

		t.Run("Should resolve no caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingJwtCallerBeforeEach(t)

			caller, err := suite.sut.Resolve(credentials)

			assert.NoError(t, err)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given a bearer token that does not verify", func(t *testing.T) {
		t.Parallel()

		credentials := &core_interfaces.CallerCredentials{RoutePath: siwxRoutePath, Authorization: "Bearer a-token"}

		initSuite := func(suite *WhenResolvingJwtCallerTestingSuite) {
			suite.mockJwtValidator.EXPECT().Verify("a-token").Return(common_tests.RandomEthAddress(), assert.AnError)
		}

		t.Run("Should return an UnauthorizedError", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingJwtCallerBeforeEach(t)
			initSuite(suite)

			caller, err := suite.sut.Resolve(credentials)

			assert.Nil(t, caller)
			var unauthorizedError *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedError)
			assert.Equal(t, "invalid_token", unauthorizedError.Code)
		})
	})

	t.Run("Given a bearer token that verifies", func(t *testing.T) {
		t.Parallel()

		owner := common_tests.RandomEthAddress()
		credentials := &core_interfaces.CallerCredentials{RoutePath: siwxRoutePath, Authorization: "Bearer a-token"}

		initSuite := func(suite *WhenResolvingJwtCallerTestingSuite) {
			suite.mockJwtValidator.EXPECT().Verify("a-token").Return(owner, nil)
		}

		// A session is not single-use, so there is no proof to claim.
		t.Run("Should resolve the bearer's address without a proof", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingJwtCallerBeforeEach(t)
			initSuite(suite)

			caller, err := suite.sut.Resolve(credentials)

			assert.NoError(t, err)
			assert.Equal(t, &core_interfaces.ResolvedCaller{Address: owner.Hex()}, caller)
		})
	})
}
