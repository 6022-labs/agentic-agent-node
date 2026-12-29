package use_cases

import (
	"context"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	access_helpers "github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"

	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/responses"
)

type UpdatePaymentReceiveRule struct {
	paymentReceiveRuleClient gateway_interfaces.PaymentReceiveRuleClientInterface
}

func NewUpdatePaymentReceiveRule(
	paymentReceiveRuleClient gateway_interfaces.PaymentReceiveRuleClientInterface,
) *UpdatePaymentReceiveRule {
	return &UpdatePaymentReceiveRule{paymentReceiveRuleClient: paymentReceiveRuleClient}
}

func (u *UpdatePaymentReceiveRule) Execute(
	ctx context.Context,
	request *requests.UpdatePaymentReceiveRuleRequest,
) (*responses.PaymentReceiveRuleResponse, error) {
	if err := access_helpers.RequirePermission(ctx, access.ScopePayments, access.LevelWrite); err != nil {
		return nil, err
	}
	rule, err := u.paymentReceiveRuleClient.Update(ctx, request.Id.String(), request.ToExternalPaymentReceiveRule())
	if err != nil {
		return nil, err
	}
	return responses.ToPaymentReceiveRuleResponse(rule), nil
}
