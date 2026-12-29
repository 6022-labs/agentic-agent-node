package use_cases_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/payment_mocks/services_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenUpdatingPaymentSpendRuleTestingSuite struct {
	sut *use_cases.UpdatePaymentSpendRule

	mockPaymentSpendRuleClient *interfaces_mocks.MockPaymentSpendRuleClientInterface
}

func WhenUpdatingPaymentSpendRuleBeforeEach(t *testing.T) *WhenUpdatingPaymentSpendRuleTestingSuite {
	mockController := gomock.NewController(t)

	mockPaymentSpendRuleClient := interfaces_mocks.NewMockPaymentSpendRuleClientInterface(mockController)

	return &WhenUpdatingPaymentSpendRuleTestingSuite{
		sut: use_cases.NewUpdatePaymentSpendRule(mockPaymentSpendRuleClient),

		mockPaymentSpendRuleClient: mockPaymentSpendRuleClient,
	}
}

func TestWhenUpdatingPaymentSpendRule(t *testing.T) {
	t.Parallel()

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingPaymentSpendRuleBeforeEach(t)

			_, err := suite.sut.Execute(
				common_tests.ContextLackingPermission(access.ScopePayments, access.LevelWrite),
				nil,
			)

			var forbiddenErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &forbiddenErr)
			assert.Equal(t, "permission_denied", forbiddenErr.Code)
		})
	})

	ruleId := uuid.New()

	t.Run("Given the runtime accepts the updated rule", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingPaymentSpendRuleTestingSuite) {
			suite.mockPaymentSpendRuleClient.EXPECT().
				Update(gomock.Any(), ruleId.String(), gomock.Any()).
				DoAndReturn(func(_ context.Context, id string, rule *models.ExternalPaymentSpendRule) (*models.ExternalPaymentSpendRule, error) {
					assert.Equal(t, "Renamed", rule.Name)
					rule.Id = id
					return rule, nil
				}).
				Times(1)
		}

		t.Run("Should forward the rule and return it", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingPaymentSpendRuleBeforeEach(t)
			initSuite(suite)

			rule, err := suite.sut.Execute(
				common_tests.ContextWithPermission(access.ScopePayments, access.LevelWrite),
				&requests.UpdatePaymentSpendRuleRequest{
					Id: ruleId,
					SavePaymentSpendRuleRequest: requests.SavePaymentSpendRuleRequest{
						Name:   "Renamed",
						Method: "x402",
						Config: json.RawMessage(`{"network":"eip155:80002"}`),
					},
				},
			)

			assert.NoError(t, err)
			assert.Equal(t, ruleId.String(), rule.Id)
		})
	})

	t.Run("Given the rule does not exist", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingPaymentSpendRuleTestingSuite) {
			suite.mockPaymentSpendRuleClient.EXPECT().
				Update(gomock.Any(), ruleId.String(), gomock.Any()).
				Return(nil, apperrors.NewNotFoundError("rule_not_found", "no such rule")).
				Times(1)
		}

		t.Run("Should pass the not found error through", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingPaymentSpendRuleBeforeEach(t)
			initSuite(suite)

			rule, err := suite.sut.Execute(
				common_tests.ContextWithPermission(access.ScopePayments, access.LevelWrite),
				&requests.UpdatePaymentSpendRuleRequest{Id: ruleId},
			)

			assert.Nil(t, rule)
			var notFoundErr *apperrors.NotFoundError
			assert.ErrorAs(t, err, &notFoundErr)
		})
	})
}
