package services_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/gateway/core/services"
	core_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	core_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/core_mocks/services_mocks/interfaces_mocks"
	"github.com/ethereum/go-ethereum/common"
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

		credentials := &core_interfaces.CallerCredentials{}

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

		credentials := &core_interfaces.CallerCredentials{Authorization: "Basic abc"}

		t.Run("Should resolve no caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingJwtCallerBeforeEach(t)

			caller, err := suite.sut.Resolve(credentials)

			assert.NoError(t, err)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given an empty bearer token", func(t *testing.T) {
		t.Parallel()

		credentials := &core_interfaces.CallerCredentials{Authorization: "Bearer   "}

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

		credentials := &core_interfaces.CallerCredentials{Authorization: "Bearer a-token"}

		initSuite := func(suite *WhenResolvingJwtCallerTestingSuite) {
			suite.mockJwtValidator.EXPECT().Verify("a-token").Return(common.Address{}, assert.AnError)
		}

		// An unusable session leaves the caller anonymous, so they can still pay.
		t.Run("Should resolve no caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingJwtCallerBeforeEach(t)
			initSuite(suite)

			caller, err := suite.sut.Resolve(credentials)

			assert.NoError(t, err)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given a bearer token that verifies", func(t *testing.T) {
		t.Parallel()

		owner := common_tests.RandomEthAddress()
		credentials := &core_interfaces.CallerCredentials{Authorization: "Bearer a-token"}

		initSuite := func(suite *WhenResolvingJwtCallerTestingSuite) {
			suite.mockJwtValidator.EXPECT().Verify("a-token").Return(owner, nil)
		}

		t.Run("Should resolve the bearer's address", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingJwtCallerBeforeEach(t)
			initSuite(suite)

			caller, err := suite.sut.Resolve(credentials)

			assert.NoError(t, err)
			assert.Equal(t, &core_interfaces.ResolvedCaller{Address: owner.Hex()}, caller)
		})
	})
}
