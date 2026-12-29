package use_cases_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	access_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_access/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_access_mocks/repositories_mocks"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_access_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenCreatingAccessGrantTestingSuite struct {
	sut *use_cases.CreateAccessGrant

	mockAccessGrantRepository *repositories_mocks.MockAccessGrantRepositoryInterface
	mockApiKeyGenerator       *interfaces_mocks.MockApiKeyGeneratorInterface
}

func WhenCreatingAccessGrantBeforeEach(t *testing.T) *WhenCreatingAccessGrantTestingSuite {
	mockController := gomock.NewController(t)

	mockAccessGrantRepository := repositories_mocks.NewMockAccessGrantRepositoryInterface(mockController)
	mockApiKeyGenerator := interfaces_mocks.NewMockApiKeyGeneratorInterface(mockController)

	return &WhenCreatingAccessGrantTestingSuite{
		sut: use_cases.NewCreateAccessGrant(mockAccessGrantRepository, mockApiKeyGenerator),

		mockAccessGrantRepository: mockAccessGrantRepository,
		mockApiKeyGenerator:       mockApiKeyGenerator,
	}
}

func TestWhenCreatingAccessGrant(t *testing.T) {
	t.Parallel()

	callerId := strings.ToLower(common_tests.RandomEthAddress().Hex())
	ctx := helpers.ContextWithCallerId(context.Background(), callerId)
	address := strings.ToLower(common_tests.RandomEthAddress().Hex())
	owner := model_builders.NewAccessGrantBuilder().WithRole(enums.AccessGrantRoleOwner).Build()
	fields := requests.AccessGrantFieldsRequest{
		Name:        "Ops",
		Permissions: access.Permissions{access.ScopeLlm: access.LevelWrite},
	}
	walletRequest := func() *requests.CreateAccessGrantRequest {
		return &requests.CreateAccessGrantRequest{
			AccessGrantFieldsRequest: fields,
			Kind:                     enums.AccessGrantKindWallet,
			Address:                  address,
		}
	}
	apiKeyRequest := func() *requests.CreateAccessGrantRequest {
		return &requests.CreateAccessGrantRequest{
			AccessGrantFieldsRequest: fields,
			Kind:                     enums.AccessGrantKindApiKey,
		}
	}

	t.Run("Given an invalid request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)

			_, err := suite.sut.Execute(ctx, &requests.CreateAccessGrantRequest{})

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "name", appErr.Field)
		})
	})

	t.Run("Given no caller id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Unauthorized without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)

			_, err := suite.sut.Execute(context.Background(), walletRequest())

			var appErr *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "missing_caller_id", appErr.Code)
		})
	})

	t.Run("Given the owner lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCreatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(nil, errors.New("db blew"))

		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, walletRequest())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "create_failed", appErr.Code)
		})
	})

	t.Run("Given the agent is not minted yet", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCreatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(nil, nil)

		}

		t.Run("Should return a ConflictError with agent_not_minted", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, walletRequest())

			var appErr *apperrors.ConflictError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "agent_not_minted", appErr.Code)
		})
	})

	t.Run("Given the API key generation fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCreatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(owner, nil)
			suite.mockApiKeyGenerator.EXPECT().Generate().Return(nil, errors.New("entropy exhausted"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, apiKeyRequest())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "create_failed", appErr.Code)
		})
	})

	t.Run("Given the wallet lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCreatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(owner, nil)
			suite.mockAccessGrantRepository.EXPECT().
				ListByAddress(gomock.Any(), address).
				Return(nil, errors.New("db blew"))

		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, walletRequest())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "create_failed", appErr.Code)
		})
	})

	t.Run("Given a wallet that already has access", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCreatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(owner, nil)
			suite.mockAccessGrantRepository.EXPECT().
				ListByAddress(gomock.Any(), address).
				Return([]models.AccessGrant{*owner}, nil)

		}

		t.Run("Should return a ConflictError with access_grant_exists", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, walletRequest())

			var appErr *apperrors.ConflictError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "access_grant_exists", appErr.Code)
		})
	})

	t.Run("Given saving the grant fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCreatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(owner, nil)
			suite.mockAccessGrantRepository.EXPECT().ListByAddress(gomock.Any(), address).Return(nil, nil)
			suite.mockAccessGrantRepository.EXPECT().Create(gomock.Any(), gomock.Any()).
				Return(nil, errors.New("db blew"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, walletRequest())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "create_failed", appErr.Code)
		})
	})

	t.Run("Given a wallet without access", func(t *testing.T) {
		t.Parallel()

		isExpected := gomock.Cond(func(grant *models.AccessGrant) bool {
			return grant.AgentId == owner.AgentId &&
				grant.Kind == enums.AccessGrantKindWallet &&
				grant.Role == enums.AccessGrantRoleMember &&
				*grant.Address == address &&
				*grant.CreatedBy == callerId
		})

		initSuite := func(suite *WhenCreatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(owner, nil)
			suite.mockAccessGrantRepository.EXPECT().ListByAddress(gomock.Any(), address).Return(nil, nil)
			suite.mockAccessGrantRepository.EXPECT().Create(gomock.Any(), isExpected).
				DoAndReturn(func(_ context.Context, grant *models.AccessGrant) (*models.AccessGrant, error) { return grant, nil }).
				Times(1)
		}

		t.Run("Should grant it the permissions on behalf of the caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, walletRequest())

			assert.NoError(t, err)
			assert.Equal(t, address, *response.Address)
			assert.Equal(t, fields.Permissions, response.Permissions)
			assert.Nil(t, response.ApiKey)
		})
	})

	t.Run("Given a wallet with an expiry", func(t *testing.T) {
		t.Parallel()

		expiresAt := time.Now().Add(time.Hour)
		expiringRequest := walletRequest()
		expiringRequest.ExpiresAt = &expiresAt

		initSuite := func(suite *WhenCreatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(owner, nil)
			suite.mockAccessGrantRepository.EXPECT().ListByAddress(gomock.Any(), address).Return(nil, nil)
			suite.mockAccessGrantRepository.EXPECT().Create(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, grant *models.AccessGrant) (*models.AccessGrant, error) { return grant, nil })
		}

		t.Run("Should store its expiry", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, expiringRequest)

			assert.NoError(t, err)
			assert.Equal(t, &expiresAt, response.ExpiresAt)
		})
	})

	t.Run("Given an API key", func(t *testing.T) {
		t.Parallel()

		expiresAt := time.Now().Add(time.Hour)
		expiringRequest := apiKeyRequest()
		expiringRequest.ExpiresAt = &expiresAt
		storesHash := gomock.Cond(func(grant *models.AccessGrant) bool {
			return grant.Kind == enums.AccessGrantKindApiKey && grant.Role == enums.AccessGrantRoleMember &&
				*grant.KeyHash == "hash"
		})

		initSuite := func(suite *WhenCreatingAccessGrantTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(owner, nil)
			suite.mockApiKeyGenerator.EXPECT().
				Generate().
				Return(&access_interfaces.GeneratedApiKey{Key: "ank_key", Hash: "hash", Prefix: "ank_ke"}, nil)
			suite.mockAccessGrantRepository.EXPECT().Create(gomock.Any(), storesHash).
				DoAndReturn(func(_ context.Context, grant *models.AccessGrant) (*models.AccessGrant, error) { return grant, nil }).
				Times(1)
		}

		t.Run("Should return the key once and store only its hash", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, expiringRequest)

			assert.NoError(t, err)
			assert.Equal(t, "ank_key", *response.ApiKey)
			assert.Equal(t, "ank_ke", *response.KeyPrefix)
			assert.Nil(t, response.Address)
		})

		t.Run("Should keep its name and expiry", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, expiringRequest)

			assert.NoError(t, err)
			assert.Equal(t, fields.Name, response.Name)
			assert.Equal(t, &expiresAt, response.ExpiresAt)
		})
	})
}
