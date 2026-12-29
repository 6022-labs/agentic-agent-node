package use_cases_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	metrics_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_access_mocks/metrics_mocks/interfaces_mocks"
	repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_access_mocks/repositories_mocks"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_access_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingCallerAccessTestingSuite struct {
	sut *use_cases.GetCallerAccess

	mockAccessGrantRepository *repositories_mocks.MockAccessGrantRepositoryInterface
	mockApiKeyGenerator       *interfaces_mocks.MockApiKeyGeneratorInterface
	mockAccessMetrics         *metrics_mocks.MockAccessMetricsInterface
}

func WhenGettingCallerAccessBeforeEach(t *testing.T) *WhenGettingCallerAccessTestingSuite {
	mockController := gomock.NewController(t)

	mockAccessGrantRepository := repositories_mocks.NewMockAccessGrantRepositoryInterface(mockController)
	mockApiKeyGenerator := interfaces_mocks.NewMockApiKeyGeneratorInterface(mockController)
	mockAccessMetrics := metrics_mocks.NewMockAccessMetricsInterface(mockController)

	return &WhenGettingCallerAccessTestingSuite{
		sut: use_cases.NewGetCallerAccess(
			mockAccessGrantRepository,
			mockApiKeyGenerator,
			mockAccessMetrics,
		),

		mockAccessGrantRepository: mockAccessGrantRepository,
		mockApiKeyGenerator:       mockApiKeyGenerator,
		mockAccessMetrics:         mockAccessMetrics,
	}
}

func TestWhenGettingCallerAccess(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	address := strings.ToLower(common_tests.RandomEthAddress().Hex())
	walletRequest := func() *requests.GetCallerAccessRequest {
		return &requests.GetCallerAccessRequest{Address: address}
	}
	apiKeyRequest := func() *requests.GetCallerAccessRequest {
		return &requests.GetCallerAccessRequest{ApiKey: "ank_key"}
	}
	owner := model_builders.NewAccessGrantBuilder().WithRole(enums.AccessGrantRoleOwner).Build()

	t.Run("Given an invalid request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingCallerAccessBeforeEach(t)

			_, err := suite.sut.Execute(ctx, &requests.GetCallerAccessRequest{})

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "address", appErr.Field)
		})
	})

	t.Run("Given the API key lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingCallerAccessTestingSuite) {
			suite.mockApiKeyGenerator.EXPECT().Hash("ank_key").Return("hash")
			suite.mockAccessGrantRepository.EXPECT().
				GetByKeyHash(gomock.Any(), "hash").
				Return(nil, errors.New("db blew"))
			suite.mockAccessMetrics.EXPECT().RecordAccessFailed(gomock.Any()).Times(1)
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingCallerAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, apiKeyRequest())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "access_lookup_failed", appErr.Code)
		})
	})

	t.Run("Given an unknown API key", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingCallerAccessTestingSuite) {
			suite.mockApiKeyGenerator.EXPECT().Hash("ank_key").Return("hash")
			suite.mockAccessGrantRepository.EXPECT().GetByKeyHash(gomock.Any(), "hash").Return(nil, nil)
			suite.mockAccessMetrics.EXPECT().RecordAccessDenied(gomock.Any()).Times(1)
		}

		t.Run("Should return Unauthorized with invalid_api_key", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingCallerAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, apiKeyRequest())

			var appErr *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "invalid_api_key", appErr.Code)
		})
	})

	t.Run("Given an expired API key", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().
			WithApiKey("hash").
			WithExpiresAt(time.Now().Add(-time.Second)).
			Build()

		initSuite := func(suite *WhenGettingCallerAccessTestingSuite) {
			suite.mockApiKeyGenerator.EXPECT().Hash("ank_key").Return("hash")
			suite.mockAccessGrantRepository.EXPECT().GetByKeyHash(gomock.Any(), "hash").Return(grant, nil)
			suite.mockAccessMetrics.EXPECT().RecordAccessDenied(gomock.Any()).Times(1)
		}

		t.Run("Should return Unauthorized with access_expired", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingCallerAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, apiKeyRequest())

			var appErr *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "access_expired", appErr.Code)
		})
	})

	t.Run("Given an API key that has not expired", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().
			WithApiKey("hash").
			WithExpiresAt(time.Now().Add(time.Hour)).
			Build()

		initSuite := func(suite *WhenGettingCallerAccessTestingSuite) {
			suite.mockApiKeyGenerator.EXPECT().Hash("ank_key").Return("hash")
			suite.mockAccessGrantRepository.EXPECT().GetByKeyHash(gomock.Any(), "hash").Return(grant, nil)
			suite.mockAccessMetrics.EXPECT().RecordAccessGranted(gomock.Any()).Times(1)
		}

		t.Run("Should return the key's caller id and permissions", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingCallerAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, apiKeyRequest())

			assert.NoError(t, err)
			assert.Equal(t, "api-key:"+grant.Id.String(), response.CallerId)
			assert.Equal(t, grant.Permissions, response.Permissions)
			assert.True(t, response.Minted)
		})
	})

	t.Run("Given the owner lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingCallerAccessTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(nil, errors.New("db blew"))
			suite.mockAccessMetrics.EXPECT().RecordAccessFailed(gomock.Any()).Times(1)
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingCallerAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, walletRequest())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "access_lookup_failed", appErr.Code)
		})
	})

	t.Run("Given the agent is not minted yet", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingCallerAccessTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(nil, nil)
			suite.mockAccessMetrics.EXPECT().RecordAccessGranted(gomock.Any()).Times(1)
		}

		t.Run("Should let any wallet in with every permission", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingCallerAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, walletRequest())

			assert.NoError(t, err)
			assert.Equal(t, address, response.CallerId)
			assert.Equal(t, "wallet", response.Kind)
			assert.Empty(t, response.Role)
			assert.Equal(t, access.NewFullPermissions(), response.Permissions)
			assert.False(t, response.Minted)
		})
	})

	t.Run("Given the wallet lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingCallerAccessTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(owner, nil)
			suite.mockAccessGrantRepository.EXPECT().
				ListByAddress(gomock.Any(), address).
				Return(nil, errors.New("db blew"))
			suite.mockAccessMetrics.EXPECT().RecordAccessFailed(gomock.Any()).Times(1)
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingCallerAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, walletRequest())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "access_lookup_failed", appErr.Code)
		})
	})

	t.Run("Given the wallet has no access", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingCallerAccessTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(owner, nil)
			suite.mockAccessGrantRepository.EXPECT().ListByAddress(gomock.Any(), address).Return(nil, nil)
			suite.mockAccessMetrics.EXPECT().RecordAccessDenied(gomock.Any()).Times(1)
		}

		t.Run("Should return Unauthorized with not_authorized", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingCallerAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, walletRequest())

			var appErr *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "not_authorized", appErr.Code)
		})
	})

	t.Run("Given the wallet's access has expired", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().
			WithAddress(address).
			WithExpiresAt(time.Now().Add(-time.Second)).
			Build()

		initSuite := func(suite *WhenGettingCallerAccessTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(owner, nil)
			suite.mockAccessGrantRepository.EXPECT().
				ListByAddress(gomock.Any(), address).
				Return([]models.AccessGrant{*grant}, nil)
			suite.mockAccessMetrics.EXPECT().RecordAccessDenied(gomock.Any()).Times(1)
		}

		t.Run("Should return Unauthorized with access_expired", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingCallerAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, walletRequest())

			var appErr *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "access_expired", appErr.Code)
		})
	})

	t.Run("Given a granted wallet", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().WithAddress(address).Build()

		initSuite := func(suite *WhenGettingCallerAccessTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(owner, nil)
			suite.mockAccessGrantRepository.EXPECT().
				ListByAddress(gomock.Any(), address).
				Return([]models.AccessGrant{*grant}, nil)
			suite.mockAccessMetrics.EXPECT().RecordAccessGranted(gomock.Any()).Times(1)
		}

		t.Run("Should return the wallet's permissions", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingCallerAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, walletRequest())

			assert.NoError(t, err)
			assert.Equal(t, "wallet", response.Kind)
			assert.Equal(t, "member", response.Role)
			assert.Equal(t, grant.Permissions, response.Permissions)
			assert.True(t, response.Minted)
		})
	})

	t.Run("Given a wallet that also holds a system grant", func(t *testing.T) {
		t.Parallel()

		wallet := model_builders.NewAccessGrantBuilder().WithAddress(address).Build()
		agent := model_builders.NewAccessGrantBuilder().
			WithAddress(address).
			WithRole(enums.AccessGrantRoleAgent).
			Build()

		initSuite := func(suite *WhenGettingCallerAccessTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				GetByRole(gomock.Any(), enums.AccessGrantRoleOwner).
				Return(owner, nil)
			suite.mockAccessGrantRepository.EXPECT().
				ListByAddress(gomock.Any(), address).
				Return([]models.AccessGrant{*wallet, *agent}, nil)
			suite.mockAccessMetrics.EXPECT().RecordAccessGranted(gomock.Any()).Times(1)
		}

		t.Run("Should return the system role with every permission", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingCallerAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, walletRequest())

			assert.NoError(t, err)
			assert.Equal(t, "agent", response.Role)
			assert.Equal(t, access.NewFullPermissions(), response.Permissions)
		})
	})
}
