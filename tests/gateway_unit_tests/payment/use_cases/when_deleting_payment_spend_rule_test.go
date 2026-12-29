package use_cases_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/payment_mocks/services_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenDeletingPaymentSpendRuleTestingSuite struct {
	sut *use_cases.DeletePaymentSpendRule

	mockPaymentSpendRuleClient *interfaces_mocks.MockPaymentSpendRuleClientInterface
}

func WhenDeletingPaymentSpendRuleBeforeEach(t *testing.T) *WhenDeletingPaymentSpendRuleTestingSuite {
	mockController := gomock.NewController(t)

	mockPaymentSpendRuleClient := interfaces_mocks.NewMockPaymentSpendRuleClientInterface(mockController)

	return &WhenDeletingPaymentSpendRuleTestingSuite{
		sut: use_cases.NewDeletePaymentSpendRule(mockPaymentSpendRuleClient),

		mockPaymentSpendRuleClient: mockPaymentSpendRuleClient,
	}
}

func TestWhenDeletingPaymentSpendRule(t *testing.T) {
	t.Parallel()

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingPaymentSpendRuleBeforeEach(t)

			err := suite.sut.Execute(
				common_tests.ContextLackingPermission(access.ScopePayments, access.LevelWrite),
				nil,
			)

			var forbiddenErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &forbiddenErr)
			assert.Equal(t, "permission_denied", forbiddenErr.Code)
		})
	})

	ruleId := uuid.New()

	t.Run("Given the rule is deleted", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeletingPaymentSpendRuleTestingSuite) {
			suite.mockPaymentSpendRuleClient.EXPECT().Delete(gomock.Any(), ruleId.String()).Return(nil).Times(1)
		}

		t.Run("Should delete without error", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingPaymentSpendRuleBeforeEach(t)
			initSuite(suite)

			assert.NoError(
				t,
				suite.sut.Execute(
					common_tests.ContextWithPermission(access.ScopePayments, access.LevelWrite),
					&requests.DeletePaymentSpendRuleRequest{Id: ruleId},
				),
			)
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeletingPaymentSpendRuleTestingSuite) {
			suite.mockPaymentSpendRuleClient.EXPECT().
				Delete(gomock.Any(), ruleId.String()).
				Return(assert.AnError).
				Times(1)
		}

		t.Run("Should pass the error through", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingPaymentSpendRuleBeforeEach(t)
			initSuite(suite)

			assert.ErrorIs(
				t,
				suite.sut.Execute(
					common_tests.ContextWithPermission(access.ScopePayments, access.LevelWrite),
					&requests.DeletePaymentSpendRuleRequest{Id: ruleId},
				),
				assert.AnError,
			)
		})
	})
}
