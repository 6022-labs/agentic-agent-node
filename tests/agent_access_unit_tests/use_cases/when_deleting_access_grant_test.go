package use_cases_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_access_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenDeletingAccessGrantTestingSuite struct {
	sut *use_cases.DeleteAccessGrant

	mockAccessGrantRepository *repositories_mocks.MockAccessGrantRepositoryInterface
}

func WhenDeletingAccessGrantBeforeEach(t *testing.T) *WhenDeletingAccessGrantTestingSuite {
	mockController := gomock.NewController(t)

	mockAccessGrantRepository := repositories_mocks.NewMockAccessGrantRepositoryInterface(mockController)

	return &WhenDeletingAccessGrantTestingSuite{
		sut: use_cases.NewDeleteAccessGrant(mockAccessGrantRepository),

		mockAccessGrantRepository: mockAccessGrantRepository,
	}
}

func TestWhenDeletingAccessGrant(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	id := uuid.New()
	request := &requests.DeleteAccessGrantRequest{Id: id}

	t.Run("Given the grant lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeletingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().GetById(gomock.Any(), id).Return(nil, errors.New("db blew"))

		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingAccessGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request)

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "access_lookup_failed", appErr.Code)
		})
	})

	t.Run("Given the grant does not exist", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeletingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().GetById(gomock.Any(), id).Return(nil, nil)

		}

		t.Run("Should return NotFoundError", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingAccessGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request)

			var appErr *apperrors.NotFoundError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "access_grant_not_found", appErr.Code)
		})
	})

	t.Run("Given the owner grant", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeletingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetById(gomock.Any(), id).
				Return(model_builders.NewAccessGrantBuilder().WithRole(enums.AccessGrantRoleOwner).Build(), nil)

		}

		t.Run("Should return a ConflictError with system_grant", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingAccessGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request)

			var appErr *apperrors.ConflictError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "system_grant", appErr.Code)
		})
	})

	t.Run("Given the agent grant", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeletingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetById(gomock.Any(), id).
				Return(model_builders.NewAccessGrantBuilder().WithRole(enums.AccessGrantRoleAgent).Build(), nil)

		}

		t.Run("Should return a ConflictError with system_grant", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingAccessGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request)

			var appErr *apperrors.ConflictError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "system_grant", appErr.Code)
		})
	})

	t.Run("Given deleting the grant fails", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().Build()

		initSuite := func(suite *WhenDeletingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().GetById(gomock.Any(), id).Return(grant, nil)
			suite.mockAccessGrantRepository.EXPECT().DeleteById(gomock.Any(), grant.Id).Return(errors.New("db blew"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingAccessGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request)

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "delete_failed", appErr.Code)
		})
	})

	t.Run("Given a member grant", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().Build()

		initSuite := func(suite *WhenDeletingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().GetById(gomock.Any(), id).Return(grant, nil)
			suite.mockAccessGrantRepository.EXPECT().DeleteById(gomock.Any(), grant.Id).Return(nil).Times(1)
		}

		t.Run("Should delete it", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingAccessGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
		})
	})
}
