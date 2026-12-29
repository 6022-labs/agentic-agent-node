package use_cases_test

import (
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/access_mocks/services_mocks/interfaces_mocks"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenCreatingAccessGrantTestingSuite struct {
	sut *use_cases.CreateAccessGrant

	mockAccessClient *interfaces_mocks.MockAccessClientInterface
}

func WhenCreatingAccessGrantBeforeEach(t *testing.T) *WhenCreatingAccessGrantTestingSuite {
	mockController := gomock.NewController(t)

	mockAccessClient := interfaces_mocks.NewMockAccessClientInterface(mockController)

	return &WhenCreatingAccessGrantTestingSuite{
		sut: use_cases.NewCreateAccessGrant(mockAccessClient),

		mockAccessClient: mockAccessClient,
	}
}

func TestWhenCreatingAccessGrant(t *testing.T) {
	t.Parallel()

	allowedCtx := common_tests.ContextWithPermission(access.ScopeAccess, access.LevelWrite)

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)

			_, err := suite.sut.Execute(
				common_tests.ContextLackingPermission(access.ScopeAccess, access.LevelWrite),
				&requests.CreateAccessGrantRequest{Kind: "api_key"},
			)

			var appErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "permission_denied", appErr.Code)
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		runtimeErr := apperrors.NewUnavailableError("runtime_unavailable", "the runtime is unavailable", nil)

		initSuite := func(suite *WhenCreatingAccessGrantTestingSuite) {
			suite.mockAccessClient.EXPECT().
				CreateGrant(gomock.Any(), &models.ExternalSaveAccessGrantPayload{Kind: "api_key"}).
				Return(nil, runtimeErr)
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(allowedCtx, &requests.CreateAccessGrantRequest{Kind: "api_key"})

			assert.Same(t, runtimeErr, err)
		})
	})

	t.Run("Given the runtime creates the API key", func(t *testing.T) {
		t.Parallel()

		fields := requests.AccessGrantFieldsRequest{
			Name:        "Ops",
			Permissions: access.Permissions{access.ScopeLlm: access.LevelRead},
		}
		expiresAt := lo.ToPtr(time.Now().Add(time.Hour))

		initSuite := func(suite *WhenCreatingAccessGrantTestingSuite) {
			suite.mockAccessClient.EXPECT().
				CreateGrant(gomock.Any(), &models.ExternalSaveAccessGrantPayload{
					Kind:        "api_key",
					Name:        fields.Name,
					Permissions: fields.Permissions,
					ExpiresAt:   expiresAt,
				}).
				Return(&models.ExternalCreatedAccessGrantPayload{
					ExternalAccessGrantPayload: models.ExternalAccessGrantPayload{Permissions: fields.Permissions},
					ApiKey:                     lo.ToPtr("ank_key"),
				}, nil)
		}

		t.Run("Should return the API key and its permissions", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(
				allowedCtx,
				&requests.CreateAccessGrantRequest{
					AccessGrantFieldsRequest: fields,
					Kind:                     "api_key",
					ExpiresAt:                expiresAt,
				},
			)

			assert.NoError(t, err)
			assert.Equal(t, "ank_key", *response.ApiKey)
			assert.Equal(t, fields.Permissions, response.Permissions)
		})
	})
}
