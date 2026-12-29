package use_cases

import (
	"context"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	access_helpers "github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"

	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/responses"
)

type ListPaymentSpendRules struct {
	paymentSpendRuleClient gateway_interfaces.PaymentSpendRuleClientInterface
}

func NewListPaymentSpendRules(
	paymentSpendRuleClient gateway_interfaces.PaymentSpendRuleClientInterface,
) *ListPaymentSpendRules {
	return &ListPaymentSpendRules{paymentSpendRuleClient: paymentSpendRuleClient}
}

func (u *ListPaymentSpendRules) Execute(ctx context.Context) (*responses.ListPaymentSpendRulesResponse, error) {
	if err := access_helpers.RequirePermission(ctx, access.ScopePayments, access.LevelRead); err != nil {
		return nil, err
	}
	rules, err := u.paymentSpendRuleClient.List(ctx)
	if err != nil {
		return nil, err
	}
	return responses.ToListPaymentSpendRulesResponse(rules), nil
}
