package use_cases

import (
	"context"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	access_helpers "github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"

	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/payment/services/interfaces"
)

type DeletePaymentSpendPolicy struct {
	paymentSpendPolicyClient gateway_interfaces.PaymentSpendPolicyClientInterface
}

func NewDeletePaymentSpendPolicy(
	paymentSpendPolicyClient gateway_interfaces.PaymentSpendPolicyClientInterface,
) *DeletePaymentSpendPolicy {
	return &DeletePaymentSpendPolicy{paymentSpendPolicyClient: paymentSpendPolicyClient}
}

func (u *DeletePaymentSpendPolicy) Execute(ctx context.Context) error {
	if err := access_helpers.RequirePermission(ctx, access.ScopePayments, access.LevelWrite); err != nil {
		return err
	}
	return u.paymentSpendPolicyClient.Delete(ctx)
}
