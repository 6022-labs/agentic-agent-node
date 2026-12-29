package use_cases_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/access_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenListingAccessGrantsTestingSuite struct {
	sut *use_cases.ListAccessGrants

	mockAccessClient *interfaces_mocks.MockAccessClientInterface
}

func WhenListingAccessGrantsBeforeEach(t *testing.T) *WhenListingAccessGrantsTestingSuite {
	mockController := gomock.NewController(t)

	mockAccessClient := interfaces_mocks.NewMockAccessClientInterface(mockController)

	return &WhenListingAccessGrantsTestingSuite{
		sut: use_cases.NewListAccessGrants(mockAccessClient),

		mockAccessClient: mockAccessClient,
	}
}

func TestWhenListingAccessGrants(t *testing.T) {
	t.Parallel()

	allowedCtx := common_tests.ContextWithPermission(access.ScopeAccess, access.LevelRead)

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAccessGrantsBeforeEach(t)

			_, err := suite.sut.Execute(common_tests.ContextLackingPermission(access.ScopeAccess, access.LevelRead))

			var appErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "permission_denied", appErr.Code)
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		runtimeErr := apperrors.NewUnavailableError("runtime_unavailable", "the runtime is unavailable", nil)

		initSuite := func(suite *WhenListingAccessGrantsTestingSuite) {
			suite.mockAccessClient.EXPECT().ListGrants(gomock.Any()).Return(nil, runtimeErr)
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAccessGrantsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(allowedCtx)

			assert.Same(t, runtimeErr, err)
		})
	})

	t.Run("Given the runtime returns the grants", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingAccessGrantsTestingSuite) {
			suite.mockAccessClient.EXPECT().
				ListGrants(gomock.Any()).
				Return(&models.ExternalAccessGrantListPayload{Grants: []models.ExternalAccessGrantPayload{{Name: "Ops"}}}, nil)
		}

		t.Run("Should return the grants", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAccessGrantsBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(allowedCtx)

			assert.NoError(t, err)
			assert.Len(t, response.Grants, 1)
			assert.Equal(t, "Ops", response.Grants[0].Name)
		})
	})
}
