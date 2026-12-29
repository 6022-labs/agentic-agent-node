package use_cases_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/reasoning_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingAgentGuidanceTestingSuite struct {
	sut *use_cases.GetAgentGuidance

	mockAgentGuidanceClient *interfaces_mocks.MockAgentGuidanceClientInterface
}

func WhenGettingAgentGuidanceBeforeEach(t *testing.T) *WhenGettingAgentGuidanceTestingSuite {
	mockController := gomock.NewController(t)

	mockAgentGuidanceClient := interfaces_mocks.NewMockAgentGuidanceClientInterface(mockController)

	return &WhenGettingAgentGuidanceTestingSuite{
		sut:                     use_cases.NewGetAgentGuidance(mockAgentGuidanceClient),
		mockAgentGuidanceClient: mockAgentGuidanceClient,
	}
}

func TestWhenGettingAgentGuidance(t *testing.T) {
	t.Parallel()

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentGuidanceBeforeEach(t)

			_, err := suite.sut.Execute(common_tests.ContextLackingPermission(access.ScopeIdentity, access.LevelRead))

			var forbiddenErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &forbiddenErr)
			assert.Equal(t, "permission_denied", forbiddenErr.Code)
		})
	})

	t.Run("Given the runtime answers 404", func(t *testing.T) {
		t.Parallel()

		runtimeErr := apperrors.NewNotFoundError("not_found", "resource not found")
		initSuite := func(suite *WhenGettingAgentGuidanceTestingSuite) {
			suite.mockAgentGuidanceClient.EXPECT().Get(gomock.Any()).Return(nil, runtimeErr)
		}

		t.Run("Should surface the NotFoundError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentGuidanceBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeIdentity, access.LevelRead))

			assert.Same(t, runtimeErr, err)
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		runtimeErr := apperrors.NewUnavailableError("runtime_unavailable", "the runtime is unavailable", nil)
		initSuite := func(suite *WhenGettingAgentGuidanceTestingSuite) {
			suite.mockAgentGuidanceClient.EXPECT().Get(gomock.Any()).Return(nil, runtimeErr)
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentGuidanceBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeIdentity, access.LevelRead))

			assert.Same(t, runtimeErr, err)
		})
	})

	t.Run("Given the runtime returns the guidance", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentGuidanceTestingSuite) {
			suite.mockAgentGuidanceClient.EXPECT().
				Get(gomock.Any()).
				Return(&models.ExternalAgentGuidancePayload{Content: "answer concisely"}, nil)
		}

		t.Run("Should return the content", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentGuidanceBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeIdentity, access.LevelRead))

			assert.NoError(t, err)
			assert.Equal(t, "answer concisely", resp.Content)
		})
	})
}
