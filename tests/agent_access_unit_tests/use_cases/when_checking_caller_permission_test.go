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
	repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_access_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenCheckingCallerPermissionTestingSuite struct {
	sut *use_cases.CheckCallerPermission

	mockAccessGrantRepository *repositories_mocks.MockAccessGrantRepositoryInterface
}

func WhenCheckingCallerPermissionBeforeEach(t *testing.T) *WhenCheckingCallerPermissionTestingSuite {
	mockController := gomock.NewController(t)

	mockAccessGrantRepository := repositories_mocks.NewMockAccessGrantRepositoryInterface(mockController)

	return &WhenCheckingCallerPermissionTestingSuite{
		sut: use_cases.NewCheckCallerPermission(mockAccessGrantRepository),

		mockAccessGrantRepository: mockAccessGrantRepository,
	}
}

func TestWhenCheckingCallerPermission(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	address := strings.ToLower(common_tests.RandomEthAddress().Hex())
	request := func(callerId string) *requests.CheckCallerPermissionRequest {
		return &requests.CheckCallerPermissionRequest{
			CallerId: callerId,
			Scope:    access.ScopeMemory,
			Level:    access.LevelWrite,
		}
	}

	t.Run("Given an invalid request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingCallerPermissionBeforeEach(t)

			_, err := suite.sut.Execute(ctx, request(""))

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "callerId", appErr.Field)
		})
	})

	t.Run("Given the grant lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCheckingCallerPermissionTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				ListByAddress(gomock.Any(), address).
				Return(nil, errors.New("db blew"))

		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingCallerPermissionBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request(address))

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "access_lookup_failed", appErr.Code)
		})
	})

	t.Run("Given a wallet without access", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCheckingCallerPermissionTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().ListByAddress(gomock.Any(), address).Return(nil, nil)

		}

		t.Run("Should refuse the caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingCallerPermissionBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request(address))

			assert.NoError(t, err)
			assert.False(t, response.Allowed)
		})
	})

	t.Run("Given a wallet that can only read the scope when write is required", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().
			WithPermissions(access.Permissions{access.ScopeMemory: access.LevelRead}).
			Build()

		initSuite := func(suite *WhenCheckingCallerPermissionTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				ListByAddress(gomock.Any(), address).
				Return([]models.AccessGrant{*grant}, nil)

		}

		t.Run("Should refuse the caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingCallerPermissionBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request(address))

			assert.NoError(t, err)
			assert.False(t, response.Allowed)
		})
	})

	t.Run("Given a wallet with the required level on another scope only", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().
			WithPermissions(access.Permissions{access.ScopeTools: access.LevelWrite}).
			Build()

		initSuite := func(suite *WhenCheckingCallerPermissionTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				ListByAddress(gomock.Any(), address).
				Return([]models.AccessGrant{*grant}, nil)

		}

		t.Run("Should refuse the caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingCallerPermissionBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request(address))

			assert.NoError(t, err)
			assert.False(t, response.Allowed)
		})
	})

	t.Run("Given a wallet with the required level on the scope", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().
			WithPermissions(access.Permissions{access.ScopeMemory: access.LevelWrite}).
			Build()

		initSuite := func(suite *WhenCheckingCallerPermissionTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				ListByAddress(gomock.Any(), address).
				Return([]models.AccessGrant{*grant}, nil)

		}

		t.Run("Should allow the caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingCallerPermissionBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request(address))

			assert.NoError(t, err)
			assert.True(t, response.Allowed)
		})
	})

	t.Run("Given a wallet whose access has expired", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().WithExpiresAt(time.Now().Add(-time.Second)).
			WithPermissions(access.Permissions{access.ScopeMemory: access.LevelWrite}).
			Build()

		initSuite := func(suite *WhenCheckingCallerPermissionTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				ListByAddress(gomock.Any(), address).
				Return([]models.AccessGrant{*grant}, nil)

		}

		t.Run("Should refuse the caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingCallerPermissionBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request(address))

			assert.NoError(t, err)
			assert.False(t, response.Allowed)
		})
	})

	t.Run("Given the owner", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().
			WithRole(enums.AccessGrantRoleOwner).
			WithPermissions(access.Permissions{}).
			Build()

		initSuite := func(suite *WhenCheckingCallerPermissionTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				ListByAddress(gomock.Any(), address).
				Return([]models.AccessGrant{*grant}, nil)

		}

		t.Run("Should allow the caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingCallerPermissionBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request(address))

			assert.NoError(t, err)
			assert.True(t, response.Allowed)
		})
	})

	t.Run("Given a caller id with a malformed API key id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse the caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingCallerPermissionBeforeEach(t)

			response, err := suite.sut.Execute(ctx, request("api-key:nope"))

			assert.NoError(t, err)
			assert.False(t, response.Allowed)
		})
	})

	t.Run("Given a deleted API key", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().WithApiKey("hash").Build()

		initSuite := func(suite *WhenCheckingCallerPermissionTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().GetById(gomock.Any(), grant.Id).Return(nil, nil)

		}

		t.Run("Should refuse the caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingCallerPermissionBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request(grant.CallerId()))

			assert.NoError(t, err)
			assert.False(t, response.Allowed)
		})
	})

	t.Run("Given an expired API key", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().
			WithApiKey("hash").
			WithPermissions(access.Permissions{access.ScopeMemory: access.LevelWrite}).
			WithExpiresAt(time.Now().Add(-time.Second)).
			Build()

		initSuite := func(suite *WhenCheckingCallerPermissionTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().GetById(gomock.Any(), grant.Id).Return(grant, nil)

		}

		t.Run("Should refuse the caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingCallerPermissionBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request(grant.CallerId()))

			assert.NoError(t, err)
			assert.False(t, response.Allowed)
		})
	})

	t.Run("Given an API key with the required level on the scope", func(t *testing.T) {
		t.Parallel()

		grant := model_builders.NewAccessGrantBuilder().
			WithApiKey("hash").
			WithPermissions(access.Permissions{access.ScopeMemory: access.LevelWrite}).
			Build()

		initSuite := func(suite *WhenCheckingCallerPermissionTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().GetById(gomock.Any(), grant.Id).Return(grant, nil)

		}

		t.Run("Should allow the caller", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingCallerPermissionBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(ctx, request(grant.CallerId()))

			assert.NoError(t, err)
			assert.True(t, response.Allowed)
		})
	})
}
