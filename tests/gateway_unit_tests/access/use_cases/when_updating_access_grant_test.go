package use_cases_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/access_mocks/services_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenUpdatingAccessGrantTestingSuite struct {
	sut *use_cases.UpdateAccessGrant

	mockAccessClient *interfaces_mocks.MockAccessClientInterface
}

func WhenUpdatingAccessGrantBeforeEach(t *testing.T) *WhenUpdatingAccessGrantTestingSuite {
	mockController := gomock.NewController(t)

	mockAccessClient := interfaces_mocks.NewMockAccessClientInterface(mockController)

	return &WhenUpdatingAccessGrantTestingSuite{
		sut: use_cases.NewUpdateAccessGrant(mockAccessClient),

		mockAccessClient: mockAccessClient,
	}
}

func TestWhenUpdatingAccessGrant(t *testing.T) {
	t.Parallel()

	allowedCtx := common_tests.ContextWithPermission(access.ScopeAccess, access.LevelWrite)
	id := uuid.New()

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingAccessGrantBeforeEach(t)

			_, err := suite.sut.Execute(
				common_tests.ContextLackingPermission(access.ScopeAccess, access.LevelWrite),
				&requests.UpdateAccessGrantRequest{Id: id},
			)

			var appErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "permission_denied", appErr.Code)
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		runtimeErr := apperrors.NewUnavailableError("runtime_unavailable", "the runtime is unavailable", nil)

		initSuite := func(suite *WhenUpdatingAccessGrantTestingSuite) {
			suite.mockAccessClient.EXPECT().UpdateGrant(gomock.Any(), id, gomock.Any()).Return(nil, runtimeErr)
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(allowedCtx, &requests.UpdateAccessGrantRequest{Id: id})

			assert.Same(t, runtimeErr, err)
		})
	})

	t.Run("Given the runtime updates the grant", func(t *testing.T) {
		t.Parallel()

		fields := requests.AccessGrantFieldsRequest{
			Name:        "Ops",
			Permissions: access.Permissions{access.ScopeLlm: access.LevelRead},
		}

		initSuite := func(suite *WhenUpdatingAccessGrantTestingSuite) {
			suite.mockAccessClient.EXPECT().
				UpdateGrant(gomock.Any(), id, &models.ExternalSaveAccessGrantPayload{
					Name:        fields.Name,
					Permissions: fields.Permissions,
				}).
				Return(&models.ExternalAccessGrantPayload{
					Name:        fields.Name,
					Permissions: fields.Permissions,
				}, nil)
		}

		t.Run("Should return the updated grant", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingAccessGrantBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(
				allowedCtx,
				&requests.UpdateAccessGrantRequest{AccessGrantFieldsRequest: fields, Id: id},
			)

			assert.NoError(t, err)
			assert.Equal(t, "Ops", response.Name)
			assert.Equal(t, fields.Permissions, response.Permissions)
		})
	})
}
