package use_cases_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases/responses"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/identity_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingAgentRegistrationTestingSuite struct {
	sut *use_cases.GetAgentRegistration

	mockAgentRegistrationClient *interfaces_mocks.MockAgentRegistrationClientInterface
}

func WhenGettingAgentRegistrationBeforeEach(t *testing.T) *WhenGettingAgentRegistrationTestingSuite {
	mockAgentRegistrationClient := interfaces_mocks.NewMockAgentRegistrationClientInterface(gomock.NewController(t))

	return &WhenGettingAgentRegistrationTestingSuite{
		sut:                         use_cases.NewGetAgentRegistration(mockAgentRegistrationClient),
		mockAgentRegistrationClient: mockAgentRegistrationClient,
	}
}

func TestWhenGettingAgentRegistration(t *testing.T) {
	t.Parallel()

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentRegistrationBeforeEach(t)

			_, err := suite.sut.Execute(common_tests.ContextLackingPermission(access.ScopeIdentity, access.LevelRead))

			var forbiddenErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &forbiddenErr)
			assert.Equal(t, "permission_denied", forbiddenErr.Code)
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		runtimeErr := apperrors.NewUnavailableError("runtime_unavailable", "the runtime is unavailable", nil)
		initSuite := func(suite *WhenGettingAgentRegistrationTestingSuite) {
			suite.mockAgentRegistrationClient.EXPECT().Get(gomock.Any()).Return(nil, runtimeErr)
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentRegistrationBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeIdentity, access.LevelRead))

			assert.Same(t, runtimeErr, err)
		})
	})

	t.Run("Given the runtime returns the registration draft", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentRegistrationTestingSuite) {
			suite.mockAgentRegistrationClient.EXPECT().
				Get(gomock.Any()).
				Return(&models.ExternalAgentRegistrationPayload{
					Name:       "alice",
					EnsRecords: []models.ExternalKeyValue{{Key: "url", Value: "https://agent.example.com"}},
				}, nil)
		}

		t.Run("Should return the draft with its ENS records", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentRegistrationBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeIdentity, access.LevelRead))

			assert.NoError(t, err)
			assert.Equal(t, "alice", resp.Name)
			assert.Equal(t, []responses.KeyValue{{Key: "url", Value: "https://agent.example.com"}}, resp.EnsRecords)
		})
	})
}
