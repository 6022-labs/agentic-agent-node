package use_cases_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_access_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenUpdatingAccessGrantTestingSuite struct {
	sut *use_cases.UpdateAccessGrant

	mockAccessGrantRepository *repositories_mocks.MockAccessGrantRepositoryInterface
}

func WhenUpdatingAccessGrantBeforeEach(t *testing.T) *WhenUpdatingAccessGrantTestingSuite {
	mockController := gomock.NewController(t)

	mockAccessGrantRepository := repositories_mocks.NewMockAccessGrantRepositoryInterface(mockController)

	return &WhenUpdatingAccessGrantTestingSuite{
		sut: use_cases.NewUpdateAccessGrant(mockAccessGrantRepository),

		mockAccessGrantRepository: mockAccessGrantRepository,
	}
}

func TestWhenUpdatingAccessGrant(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	id := uuid.New()
	expiresAt := time.Now().Add(time.Hour)
	request := func() *requests.UpdateAccessGrantRequest {
		return &requests.UpdateAccessGrantRequest{
			AccessGrantFieldsRequest: requests.AccessGrantFieldsRequest{
				Name:        "Renamed",
				Permissions: access.Permissions{access.ScopeTools: access.LevelRead},
			},
			Id: id,
		}
	}

	t.Run("Given an invalid request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingAccessGrantBeforeEach(t)

			_, err := suite.sut.Execute(ctx, &requests.UpdateAccessGrantRequest{Id: id})

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "name", appErr.Field)
		})
	})

	t.Run("Given the grant lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().GetById(gomock.Any(), id).Return(nil, errors.New("db blew"))

		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "access_lookup_failed", appErr.Code)
		})
	})

	t.Run("Given the grant does not exist", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().GetById(gomock.Any(), id).Return(nil, nil)

		}

		t.Run("Should return NotFoundError", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request())

			var appErr *apperrors.NotFoundError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "access_grant_not_found", appErr.Code)
		})
	})

	t.Run("Given the owner grant", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetById(gomock.Any(), id).
				Return(model_builders.NewAccessGrantBuilder().WithRole(enums.AccessGrantRoleOwner).Build(), nil)

		}

		t.Run("Should return a ConflictError with system_grant", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request())

			var appErr *apperrors.ConflictError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "system_grant", appErr.Code)
		})
	})

	t.Run("Given the agent grant", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetById(gomock.Any(), id).
				Return(model_builders.NewAccessGrantBuilder().WithRole(enums.AccessGrantRoleAgent).Build(), nil)

		}

		t.Run("Should return a ConflictError with system_grant", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request())

			var appErr *apperrors.ConflictError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "system_grant", appErr.Code)
		})
	})

	t.Run("Given an expired API key", func(t *testing.T) {
		t.Parallel()

		expired := model_builders.NewAccessGrantBuilder().
			WithApiKey("hash").
			WithExpiresAt(time.Now().Add(-time.Minute)).
			Build()

		initSuite := func(suite *WhenUpdatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().GetById(gomock.Any(), id).Return(expired, nil)
		}

		t.Run("Should return a ConflictError with access_expired", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request())

			var appErr *apperrors.ConflictError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "access_expired", appErr.Code)
		})
	})

	t.Run("Given saving the grant fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetById(gomock.Any(), id).
				Return(model_builders.NewAccessGrantBuilder().Build(), nil)
			suite.mockAccessGrantRepository.EXPECT().
				Update(gomock.Any(), gomock.Any()).
				Return(nil, errors.New("db blew"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "update_failed", appErr.Code)
		})
	})

	t.Run("Given a member grant", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetById(gomock.Any(), id).
				Return(model_builders.NewAccessGrantBuilder().Build(), nil)
			suite.mockAccessGrantRepository.EXPECT().Update(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, grant *models.AccessGrant) (*models.AccessGrant, error) { return grant, nil }).
				Times(1)
		}

		t.Run("Should replace its name and permissions", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingAccessGrantBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request())

			assert.NoError(t, err)
			assert.Equal(t, "Renamed", response.Name)
			assert.Equal(t, access.Permissions{access.ScopeTools: access.LevelRead}, response.Permissions)
		})
	})

	t.Run("Given an API key that has not expired", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetById(gomock.Any(), id).
				Return(model_builders.NewAccessGrantBuilder().WithApiKey("hash").WithExpiresAt(expiresAt).Build(), nil)
			suite.mockAccessGrantRepository.EXPECT().Update(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, grant *models.AccessGrant) (*models.AccessGrant, error) { return grant, nil }).
				Times(1)
		}

		t.Run("Should keep its expiry", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingAccessGrantBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request())

			assert.NoError(t, err)
			assert.Equal(t, "Renamed", response.Name)
			assert.Equal(t, &expiresAt, response.ExpiresAt)
		})
	})
}
