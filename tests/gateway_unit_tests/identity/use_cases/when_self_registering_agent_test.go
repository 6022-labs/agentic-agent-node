package use_cases_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/identity_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenSelfRegisteringAgentTestingSuite struct {
	sut *use_cases.SelfRegisterAgent

	mockClient *interfaces_mocks.MockAgentRegistrationClientInterface
}

func WhenSelfRegisteringAgentBeforeEach(t *testing.T) *WhenSelfRegisteringAgentTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := interfaces_mocks.NewMockAgentRegistrationClientInterface(mockController)

	return &WhenSelfRegisteringAgentTestingSuite{
		sut: use_cases.NewSelfRegisterAgent(mockClient),

		mockClient: mockClient,
	}
}

func TestWhenSelfRegisteringAgent(t *testing.T) {
	t.Parallel()

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenSelfRegisteringAgentBeforeEach(t)

			_, err := suite.sut.Execute(common_tests.ContextLackingPermission(access.ScopeIdentity, access.LevelWrite))

			var forbiddenErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &forbiddenErr)
			assert.Equal(t, "permission_denied", forbiddenErr.Code)
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		runtimeErr := apperrors.NewUnavailableError("runtime_unavailable", "the runtime is unavailable", nil)
		initSuite := func(suite *WhenSelfRegisteringAgentTestingSuite) {
			suite.mockClient.EXPECT().Self(gomock.Any()).Return(nil, runtimeErr)
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenSelfRegisteringAgentBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeIdentity, access.LevelWrite))

			assert.Same(t, runtimeErr, err)
		})
	})
}
