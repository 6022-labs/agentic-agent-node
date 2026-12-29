package use_cases

import (
	"context"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	access_helpers "github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"

	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/responses"
)

type UpdatePaymentSpendRule struct {
	paymentSpendRuleClient gateway_interfaces.PaymentSpendRuleClientInterface
}

func NewUpdatePaymentSpendRule(
	paymentSpendRuleClient gateway_interfaces.PaymentSpendRuleClientInterface,
) *UpdatePaymentSpendRule {
	return &UpdatePaymentSpendRule{paymentSpendRuleClient: paymentSpendRuleClient}
}

func (u *UpdatePaymentSpendRule) Execute(
	ctx context.Context,
	request *requests.UpdatePaymentSpendRuleRequest,
) (*responses.PaymentSpendRuleResponse, error) {
	if err := access_helpers.RequirePermission(ctx, access.ScopePayments, access.LevelWrite); err != nil {
		return nil, err
	}
	rule, err := u.paymentSpendRuleClient.Update(ctx, request.Id.String(), request.ToExternalPaymentSpendRule())
	if err != nil {
		return nil, err
	}
	return responses.ToPaymentSpendRuleResponse(rule), nil
}
