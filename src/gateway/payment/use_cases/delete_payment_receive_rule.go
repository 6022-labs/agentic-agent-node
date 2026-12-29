package use_cases

import (
	"context"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	access_helpers "github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"

	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
)

type DeletePaymentReceiveRule struct {
	paymentReceiveRuleClient gateway_interfaces.PaymentReceiveRuleClientInterface
}

func NewDeletePaymentReceiveRule(
	paymentReceiveRuleClient gateway_interfaces.PaymentReceiveRuleClientInterface,
) *DeletePaymentReceiveRule {
	return &DeletePaymentReceiveRule{paymentReceiveRuleClient: paymentReceiveRuleClient}
}

func (u *DeletePaymentReceiveRule) Execute(
	ctx context.Context,
	request *requests.DeletePaymentReceiveRuleRequest,
) error {
	if err := access_helpers.RequirePermission(ctx, access.ScopePayments, access.LevelWrite); err != nil {
		return err
	}
	return u.paymentReceiveRuleClient.Delete(ctx, request.Id.String())
}
