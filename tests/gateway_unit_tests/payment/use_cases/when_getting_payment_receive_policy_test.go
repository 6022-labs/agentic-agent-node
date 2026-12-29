package use_cases_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/payment_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingPaymentReceivePolicyTestingSuite struct {
	sut *use_cases.GetPaymentReceivePolicy

	mockPaymentReceivePolicyClient *interfaces_mocks.MockPaymentReceivePolicyClientInterface
}

func WhenGettingPaymentReceivePolicyBeforeEach(t *testing.T) *WhenGettingPaymentReceivePolicyTestingSuite {
	mockController := gomock.NewController(t)

	mockPaymentReceivePolicyClient := interfaces_mocks.NewMockPaymentReceivePolicyClientInterface(mockController)

	return &WhenGettingPaymentReceivePolicyTestingSuite{
		sut: use_cases.NewGetPaymentReceivePolicy(mockPaymentReceivePolicyClient),

		mockPaymentReceivePolicyClient: mockPaymentReceivePolicyClient,
	}
}

func TestWhenGettingPaymentReceivePolicy(t *testing.T) {
	t.Parallel()

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentReceivePolicyBeforeEach(t)

			_, err := suite.sut.Execute(common_tests.ContextLackingPermission(access.ScopePayments, access.LevelRead))

			var forbiddenErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &forbiddenErr)
			assert.Equal(t, "permission_denied", forbiddenErr.Code)
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingPaymentReceivePolicyTestingSuite) {
			suite.mockPaymentReceivePolicyClient.EXPECT().
				Get(gomock.Any()).
				Return(nil, apperrors.NewUnavailableError("runtime_unavailable", "runtime down", nil))
		}

		t.Run("Should return an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentReceivePolicyBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopePayments, access.LevelRead))

			var unavailableErr *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Equal(t, "runtime_unavailable", unavailableErr.Code)
		})
	})

	t.Run("Given the runtime refuses because the agent is not minted", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingPaymentReceivePolicyTestingSuite) {
			suite.mockPaymentReceivePolicyClient.EXPECT().
				Get(gomock.Any()).
				Return(nil, apperrors.NewConflictError("agent_not_minted", "agent identity is not minted yet")).
				Times(1)
		}

		t.Run("Should surface the ConflictError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentReceivePolicyBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopePayments, access.LevelRead))

			assert.Nil(t, result)
			var conflictErr *apperrors.ConflictError
			assert.ErrorAs(t, err, &conflictErr)
			assert.Equal(t, "agent_not_minted", conflictErr.Code)
		})
	})

	t.Run("Given the runtime returns the policy head", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingPaymentReceivePolicyTestingSuite) {
			suite.mockPaymentReceivePolicyClient.EXPECT().
				Get(gomock.Any()).
				Return(&models.ExternalPaymentReceivePolicyPayload{
					Id:                 "policy-id",
					AgentWalletAddress: "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
				}, nil).
				Times(1)
		}

		t.Run("Should return the head", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentReceivePolicyBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopePayments, access.LevelRead))

			assert.NoError(t, err)
			assert.Equal(t, "policy-id", result.Id)
			assert.Equal(t, "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266", result.AgentWalletAddress)
		})
	})
}
