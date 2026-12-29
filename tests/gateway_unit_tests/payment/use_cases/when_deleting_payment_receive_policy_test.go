package use_cases_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/payment_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenDeletingPaymentReceivePolicyTestingSuite struct {
	sut *use_cases.DeletePaymentReceivePolicy

	mockPaymentReceivePolicyClient *interfaces_mocks.MockPaymentReceivePolicyClientInterface
}

func WhenDeletingPaymentReceivePolicyBeforeEach(t *testing.T) *WhenDeletingPaymentReceivePolicyTestingSuite {
	mockController := gomock.NewController(t)

	mockPaymentReceivePolicyClient := interfaces_mocks.NewMockPaymentReceivePolicyClientInterface(mockController)

	return &WhenDeletingPaymentReceivePolicyTestingSuite{
		sut: use_cases.NewDeletePaymentReceivePolicy(mockPaymentReceivePolicyClient),

		mockPaymentReceivePolicyClient: mockPaymentReceivePolicyClient,
	}
}

func TestWhenDeletingPaymentReceivePolicy(t *testing.T) {
	t.Parallel()

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingPaymentReceivePolicyBeforeEach(t)

			err := suite.sut.Execute(common_tests.ContextLackingPermission(access.ScopePayments, access.LevelWrite))

			var forbiddenErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &forbiddenErr)
			assert.Equal(t, "permission_denied", forbiddenErr.Code)
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeletingPaymentReceivePolicyTestingSuite) {
			suite.mockPaymentReceivePolicyClient.EXPECT().
				Delete(gomock.Any()).
				Return(apperrors.NewUnavailableError("runtime_unavailable", "runtime down", nil)).
				Times(1)
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingPaymentReceivePolicyBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopePayments, access.LevelWrite))

			var unavailableErr *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Equal(t, "runtime_unavailable", unavailableErr.Code)
		})
	})

	t.Run("Given the runtime answers with a semantic status", func(t *testing.T) {
		t.Parallel()

		// The adapter maps the status; the use case must not flatten it into a 502.
		initSuite := func(suite *WhenDeletingPaymentReceivePolicyTestingSuite) {
			suite.mockPaymentReceivePolicyClient.EXPECT().
				Delete(gomock.Any()).
				Return(apperrors.NewConflictError("agent_not_minted", "")).
				Times(1)
		}

		t.Run("Should pass the conflict through", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingPaymentReceivePolicyBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopePayments, access.LevelWrite))

			var conflictErr *apperrors.ConflictError
			assert.ErrorAs(t, err, &conflictErr)
		})
	})

	t.Run("Given the runtime deletes the configuration", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeletingPaymentReceivePolicyTestingSuite) {
			suite.mockPaymentReceivePolicyClient.EXPECT().
				Delete(gomock.Any()).
				Return(nil).
				Times(1)
		}

		t.Run("Should not return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingPaymentReceivePolicyBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopePayments, access.LevelWrite))

			assert.NoError(t, err)
		})
	})
}
