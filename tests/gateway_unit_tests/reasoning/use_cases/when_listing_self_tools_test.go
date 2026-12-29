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

type WhenListingSelfToolsTestingSuite struct {
	sut *use_cases.ListSelfTools

	mockClient *interfaces_mocks.MockSelfToolConfigClientInterface
}

func WhenListingSelfToolsBeforeEach(t *testing.T) *WhenListingSelfToolsTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := interfaces_mocks.NewMockSelfToolConfigClientInterface(mockController)

	sut := use_cases.NewListSelfTools(mockClient)

	return &WhenListingSelfToolsTestingSuite{
		sut: sut,

		mockClient: mockClient,
	}
}

func TestWhenListingSelfTools(t *testing.T) {
	t.Parallel()

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingSelfToolsBeforeEach(t)

			_, err := suite.sut.Execute(common_tests.ContextLackingPermission(access.ScopeTools, access.LevelRead))

			var forbiddenErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &forbiddenErr)
			assert.Equal(t, "permission_denied", forbiddenErr.Code)
		})
	})

	t.Run("Given the runtime answers 404", func(t *testing.T) {
		t.Parallel()

		runtimeErr := apperrors.NewNotFoundError("not_found", "resource not found")
		initSuite := func(suite *WhenListingSelfToolsTestingSuite) {
			suite.mockClient.EXPECT().List(gomock.Any()).Return(nil, runtimeErr)
		}

		t.Run("Should surface the NotFoundError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingSelfToolsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeTools, access.LevelRead))

			assert.Same(t, runtimeErr, err)
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		runtimeErr := apperrors.NewUnavailableError("runtime_unavailable", "the runtime is unavailable", nil)
		initSuite := func(suite *WhenListingSelfToolsTestingSuite) {
			suite.mockClient.EXPECT().List(gomock.Any()).Return(nil, runtimeErr)
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingSelfToolsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeTools, access.LevelRead))

			assert.Same(t, runtimeErr, err)
		})
	})

	t.Run("Given the runtime returns the configured tools", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingSelfToolsTestingSuite) {
			suite.mockClient.EXPECT().List(gomock.Any()).Return(&models.ExternalSelfToolListPayload{
				Tools: []models.ExternalSelfToolPayload{
					{Id: "a", Name: "run_command", Description: "runs a command", Enabled: true},
					{Id: "b", Name: "list_processes", Description: "lists processes", Enabled: false},
				},
			}, nil)
		}

		t.Run("Should return Ok with the rows on the wire", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingSelfToolsBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeTools, access.LevelRead))

			assert.NoError(t, err)
			assert.Len(t, resp.Tools, 2)
			assert.Equal(t, "run_command", resp.Tools[0].Name)
			assert.True(t, resp.Tools[0].Enabled)
			assert.False(t, resp.Tools[1].Enabled)
		})
	})
}
