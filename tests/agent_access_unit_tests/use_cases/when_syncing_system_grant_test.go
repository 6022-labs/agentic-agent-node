package use_cases_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	runtime_common_repositories "github.com/6022-labs/agentic-agent-node/src/runtime_common/repositories"
	repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_access_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	runtime_common_mocks "github.com/6022-labs/agentic-agent-node/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenSyncingSystemGrantTestingSuite struct {
	sut *use_cases.SyncSystemGrant

	mockAccessGrantRepository *repositories_mocks.MockAccessGrantRepositoryInterface
	mockUnitOfWorkFactory     *runtime_common_mocks.MockUnitOfWorkFactoryInterface
	mockUnitOfWork            *runtime_common_mocks.MockUnitOfWorkInterface
}

func WhenSyncingSystemGrantBeforeEach(t *testing.T) *WhenSyncingSystemGrantTestingSuite {
	mockController := gomock.NewController(t)

	mockAccessGrantRepository := repositories_mocks.NewMockAccessGrantRepositoryInterface(mockController)
	mockUnitOfWorkFactory := runtime_common_mocks.NewMockUnitOfWorkFactoryInterface(mockController)
	mockUnitOfWork := runtime_common_mocks.NewMockUnitOfWorkInterface(mockController)
	mockUnitOfWork.EXPECT().Context().Return(context.Background()).AnyTimes()

	return &WhenSyncingSystemGrantTestingSuite{
		sut: use_cases.NewSyncSystemGrant(mockAccessGrantRepository, mockUnitOfWorkFactory),

		mockAccessGrantRepository: mockAccessGrantRepository,
		mockUnitOfWorkFactory:     mockUnitOfWorkFactory,
		mockUnitOfWork:            mockUnitOfWork,
	}
}

func TestWhenSyncingSystemGrant(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	address := strings.ToLower(common_tests.RandomEthAddress().Hex())
	request := func() *requests.SyncSystemGrantRequest {
		return &requests.SyncSystemGrantRequest{
			AgentId: uuid.New(),
			Role:    enums.AccessGrantRoleOwner,
			Address: address,
		}
	}

	t.Run("Given an invalid request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenSyncingSystemGrantBeforeEach(t)

			err := suite.sut.Execute(ctx, &requests.SyncSystemGrantRequest{})

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "role", appErr.Field)
		})
	})

	t.Run("Given opening the unit of work fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSyncingSystemGrantTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(nil, errors.New("db blew"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSyncingSystemGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "save_failed", appErr.Code)
		})
	})

	t.Run("Given the grant lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSyncingSystemGrantTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil)
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner, runtime_common_repositories.ToLock).
				Return(nil, errors.New("db blew"))

		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSyncingSystemGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "save_failed", appErr.Code)
		})
	})

	t.Run("Given saving the grant fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSyncingSystemGrantTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil)
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner, runtime_common_repositories.ToLock).
				Return(nil, nil)
			suite.mockAccessGrantRepository.EXPECT().Create(gomock.Any(), gomock.Any()).
				Return(nil, errors.New("db blew"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSyncingSystemGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "save_failed", appErr.Code)
		})
	})

	t.Run("Given moving the grant fails", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().WithRole(enums.AccessGrantRoleOwner).Build()

		initSuite := func(suite *WhenSyncingSystemGrantTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil)
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner, runtime_common_repositories.ToLock).
				Return(grant, nil)
			suite.mockAccessGrantRepository.EXPECT().Update(gomock.Any(), gomock.Any()).
				Return(nil, errors.New("db blew"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSyncingSystemGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "save_failed", appErr.Code)
		})
	})

	t.Run("Given the wallet lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSyncingSystemGrantTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil)
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner, runtime_common_repositories.ToLock).
				Return(nil, nil)
			suite.mockAccessGrantRepository.EXPECT().Create(gomock.Any(), gomock.Any()).
				Return(nil, nil)
			suite.mockAccessGrantRepository.EXPECT().
				ListByAddress(gomock.Any(), address).
				Return(nil, errors.New("db blew"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSyncingSystemGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "save_failed", appErr.Code)
		})
	})

	t.Run("Given deleting the replaced grant fails", func(t *testing.T) {
		t.Parallel()

		wallet := model_builders.NewAccessGrantBuilder().WithAddress(address).Build()

		initSuite := func(suite *WhenSyncingSystemGrantTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil)
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner, runtime_common_repositories.ToLock).
				Return(nil, nil)
			suite.mockAccessGrantRepository.EXPECT().Create(gomock.Any(), gomock.Any()).
				Return(nil, nil)
			suite.mockAccessGrantRepository.EXPECT().
				ListByAddress(gomock.Any(), address).
				Return([]models.AccessGrant{*wallet}, nil)
			suite.mockAccessGrantRepository.EXPECT().DeleteById(gomock.Any(), wallet.Id).Return(errors.New("db blew"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSyncingSystemGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "save_failed", appErr.Code)
		})
	})

	t.Run("Given committing fails", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().
			WithRole(enums.AccessGrantRoleOwner).
			WithAddress(address).
			Build()

		initSuite := func(suite *WhenSyncingSystemGrantTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil)
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner, runtime_common_repositories.ToLock).
				Return(grant, nil)
			suite.mockUnitOfWork.EXPECT().Commit().Return(errors.New("db blew"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSyncingSystemGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "save_failed", appErr.Code)
		})
	})

	t.Run("Given the address already holds the role", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().
			WithRole(enums.AccessGrantRoleOwner).
			WithAddress(address).
			Build()

		initSuite := func(suite *WhenSyncingSystemGrantTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil)
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner, runtime_common_repositories.ToLock).
				Return(grant, nil)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil)
		}

		t.Run("Should write nothing", func(t *testing.T) {
			t.Parallel()

			suite := WhenSyncingSystemGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request())

			assert.NoError(t, err)
		})
	})

	t.Run("Given nobody holds the role yet", func(t *testing.T) {
		t.Parallel()

		isOwner := gomock.Cond(func(grant *models.AccessGrant) bool {
			return grant.Kind == enums.AccessGrantKindWallet && grant.Role == enums.AccessGrantRoleOwner &&
				*grant.Address == address
		})

		initSuite := func(suite *WhenSyncingSystemGrantTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil)
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner, runtime_common_repositories.ToLock).
				Return(nil, nil)
			suite.mockAccessGrantRepository.EXPECT().Create(gomock.Any(), isOwner).
				Return(nil, nil).
				Times(1)
			suite.mockAccessGrantRepository.EXPECT().ListByAddress(gomock.Any(), address).Return(nil, nil)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil)
		}

		t.Run("Should create its grant", func(t *testing.T) {
			t.Parallel()

			suite := WhenSyncingSystemGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request())

			assert.NoError(t, err)
		})
	})

	t.Run("Given the agent wallet has no grant yet", func(t *testing.T) {
		t.Parallel()

		agentRequest := request()
		agentRequest.Role = enums.AccessGrantRoleAgent
		isAgentWallet := gomock.Cond(func(grant *models.AccessGrant) bool {
			return grant.Role == enums.AccessGrantRoleAgent && grant.Name == "Agent wallet" && *grant.Address == address
		})

		initSuite := func(suite *WhenSyncingSystemGrantTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil)
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleAgent, runtime_common_repositories.ToLock).
				Return(nil, nil)
			suite.mockAccessGrantRepository.EXPECT().Create(gomock.Any(), isAgentWallet).
				Return(nil, nil).
				Times(1)
			suite.mockAccessGrantRepository.EXPECT().ListByAddress(gomock.Any(), address).Return(nil, nil)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil)
		}

		t.Run("Should create its grant", func(t *testing.T) {
			t.Parallel()

			suite := WhenSyncingSystemGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, agentRequest)

			assert.NoError(t, err)
		})
	})

	t.Run("Given another address held the role", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().WithRole(enums.AccessGrantRoleOwner).Build()
		movesGrant := gomock.Cond(func(updated *models.AccessGrant) bool {
			return updated.Id == grant.Id && *updated.Address == address
		})

		initSuite := func(suite *WhenSyncingSystemGrantTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil)
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner, runtime_common_repositories.ToLock).
				Return(grant, nil)
			suite.mockAccessGrantRepository.EXPECT().Update(gomock.Any(), movesGrant).
				Return(grant, nil).
				Times(1)
			suite.mockAccessGrantRepository.EXPECT().ListByAddress(gomock.Any(), address).Return(nil, nil)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil)
		}

		t.Run("Should move its grant to the address", func(t *testing.T) {
			t.Parallel()

			suite := WhenSyncingSystemGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request())

			assert.NoError(t, err)
		})
	})

	t.Run("Given the new owner already had a member grant", func(t *testing.T) {
		t.Parallel()

		wallet := model_builders.NewAccessGrantBuilder().WithAddress(address).Build()
		agent := model_builders.NewAccessGrantBuilder().
			WithAddress(address).
			WithRole(enums.AccessGrantRoleAgent).
			Build()

		initSuite := func(suite *WhenSyncingSystemGrantTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil)
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner, runtime_common_repositories.ToLock).
				Return(nil, nil)
			suite.mockAccessGrantRepository.EXPECT().Create(gomock.Any(), gomock.Any()).
				Return(nil, nil)
			suite.mockAccessGrantRepository.EXPECT().
				ListByAddress(gomock.Any(), address).
				Return([]models.AccessGrant{*wallet, *agent}, nil)
			suite.mockAccessGrantRepository.EXPECT().DeleteById(gomock.Any(), wallet.Id).Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil)
		}

		t.Run("Should delete that member grant only", func(t *testing.T) {
			t.Parallel()

			suite := WhenSyncingSystemGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(ctx, request())

			assert.NoError(t, err)
		})
	})
}
