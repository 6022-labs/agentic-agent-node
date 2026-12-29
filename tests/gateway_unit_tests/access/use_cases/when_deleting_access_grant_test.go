package use_cases_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/access_mocks/services_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenDeletingAccessGrantTestingSuite struct {
	sut *use_cases.DeleteAccessGrant

	mockAccessClient *interfaces_mocks.MockAccessClientInterface
}

func WhenDeletingAccessGrantBeforeEach(t *testing.T) *WhenDeletingAccessGrantTestingSuite {
	mockController := gomock.NewController(t)

	mockAccessClient := interfaces_mocks.NewMockAccessClientInterface(mockController)

	return &WhenDeletingAccessGrantTestingSuite{
		sut: use_cases.NewDeleteAccessGrant(mockAccessClient),

		mockAccessClient: mockAccessClient,
	}
}

func TestWhenDeletingAccessGrant(t *testing.T) {
	t.Parallel()

	allowedCtx := common_tests.ContextWithPermission(access.ScopeAccess, access.LevelWrite)
	id := uuid.New()

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingAccessGrantBeforeEach(t)

			err := suite.sut.Execute(
				common_tests.ContextLackingPermission(access.ScopeAccess, access.LevelWrite),
				&requests.DeleteAccessGrantRequest{Id: id},
			)

			var appErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "permission_denied", appErr.Code)
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		runtimeErr := apperrors.NewUnavailableError("runtime_unavailable", "the runtime is unavailable", nil)

		initSuite := func(suite *WhenDeletingAccessGrantTestingSuite) {
			suite.mockAccessClient.EXPECT().DeleteGrant(gomock.Any(), id).Return(runtimeErr)
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingAccessGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(allowedCtx, &requests.DeleteAccessGrantRequest{Id: id})

			assert.Same(t, runtimeErr, err)
		})
	})

	t.Run("Given the runtime deletes the grant", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeletingAccessGrantTestingSuite) {
			suite.mockAccessClient.EXPECT().DeleteGrant(gomock.Any(), id).Return(nil)
		}

		t.Run("Should succeed without error", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingAccessGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(allowedCtx, &requests.DeleteAccessGrantRequest{Id: id})

			assert.NoError(t, err)
		})
	})
}
