package use_cases_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/access_mocks/services_mocks/interfaces_mocks"
	core_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/core_mocks/services_mocks/interfaces_mocks"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenAuthenticatingCallerTestingSuite struct {
	sut *use_cases.AuthenticateCaller

	mockJwtValidator *core_mocks.MockJwtValidatorInterface
	mockAccessClient *interfaces_mocks.MockAccessClientInterface
}

func WhenAuthenticatingCallerBeforeEach(t *testing.T) *WhenAuthenticatingCallerTestingSuite {
	mockController := gomock.NewController(t)

	mockJwtValidator := core_mocks.NewMockJwtValidatorInterface(mockController)
	mockAccessClient := interfaces_mocks.NewMockAccessClientInterface(mockController)

	return &WhenAuthenticatingCallerTestingSuite{
		sut: use_cases.NewAuthenticateCaller(mockJwtValidator, mockAccessClient),

		mockJwtValidator: mockJwtValidator,
		mockAccessClient: mockAccessClient,
	}
}

func TestWhenAuthenticatingCaller(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	address := common_tests.RandomEthAddress()
	request := func(authorization string) *requests.AuthenticateCallerRequest {
		return &requests.AuthenticateCallerRequest{Authorization: authorization}
	}

	t.Run("Given no authorization header", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Unauthorized with missing_authorization", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthenticatingCallerBeforeEach(t)

			_, err := suite.sut.Execute(ctx, request(""))

			var appErr *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "missing_authorization", appErr.Code)
		})
	})

	t.Run("Given a scheme that is not Bearer", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Unauthorized with invalid_authorization", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthenticatingCallerBeforeEach(t)

			_, err := suite.sut.Execute(ctx, request("Basic abc"))

			var appErr *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "invalid_authorization", appErr.Code)
		})
	})

	t.Run("Given an empty bearer token", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Unauthorized with missing_token", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthenticatingCallerBeforeEach(t)

			_, err := suite.sut.Execute(ctx, request("Bearer  "))

			var appErr *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "missing_token", appErr.Code)
		})
	})

	t.Run("Given an invalid session token", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAuthenticatingCallerTestingSuite) {
			suite.mockJwtValidator.EXPECT().Verify("jwt").Return(common.Address{}, errors.New("token is expired"))

		}

		t.Run("Should return Unauthorized with invalid_token", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthenticatingCallerBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request("Bearer jwt"))

			var appErr *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "invalid_token", appErr.Code)
		})
	})

	t.Run("Given the runtime refuses the caller", func(t *testing.T) {
		t.Parallel()

		runtimeErr := apperrors.NewUnauthorizedError("not_authorized", "this wallet has no access to the agent")

		initSuite := func(suite *WhenAuthenticatingCallerTestingSuite) {
			suite.mockJwtValidator.EXPECT().Verify("jwt").Return(address, nil)
			suite.mockAccessClient.EXPECT().
				GetCallerAccess(gomock.Any(), &models.ExternalGetCallerAccessPayload{Address: address.Hex()}).
				Return(nil, runtimeErr)
		}

		t.Run("Should surface the UnauthorizedError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthenticatingCallerBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ctx, request("Bearer jwt"))

			assert.Same(t, runtimeErr, err)
		})
	})

	t.Run("Given a session token of a granted wallet", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAuthenticatingCallerTestingSuite) {
			suite.mockJwtValidator.EXPECT().Verify("jwt").Return(address, nil)
			suite.mockAccessClient.EXPECT().
				GetCallerAccess(gomock.Any(), &models.ExternalGetCallerAccessPayload{Address: address.Hex()}).
				Return(&models.ExternalCallerAccessPayload{
					CallerId:    "caller",
					Kind:        "wallet",
					Role:        "owner",
					Permissions: access.Permissions{access.ScopeLlm: access.LevelRead},
					Minted:      true,
				}, nil)
		}

		t.Run("Should return the caller with its permissions", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthenticatingCallerBeforeEach(t)
			initSuite(suite)

			caller, err := suite.sut.Execute(ctx, request("Bearer jwt"))

			assert.NoError(t, err)
			assert.Equal(t, "caller", caller.Id)
			assert.Equal(t, "wallet", caller.Kind)
			assert.Equal(t, "owner", caller.Role)
			assert.True(t, caller.Minted)
			assert.True(t, caller.Permissions.Allows(access.ScopeLlm, access.LevelRead))
		})
	})

	t.Run("Given an API key", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAuthenticatingCallerTestingSuite) {
			suite.mockAccessClient.EXPECT().
				GetCallerAccess(gomock.Any(), &models.ExternalGetCallerAccessPayload{ApiKey: "ank_key"}).
				Return(&models.ExternalCallerAccessPayload{
					CallerId:    "caller",
					Kind:        "api_key",
					Role:        "member",
					Permissions: access.Permissions{access.ScopeLlm: access.LevelRead},
					Minted:      true,
				}, nil)
		}

		t.Run("Should resolve it without reading it as a session token", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthenticatingCallerBeforeEach(t)
			initSuite(suite)

			caller, err := suite.sut.Execute(ctx, request("Bearer ank_key"))

			assert.NoError(t, err)
			assert.Equal(t, "caller", caller.Id)
			assert.Equal(t, "api_key", caller.Kind)
			assert.Equal(t, "member", caller.Role)
			assert.True(t, caller.Minted)
			assert.True(t, caller.Permissions.Allows(access.ScopeLlm, access.LevelRead))
		})
	})
}
