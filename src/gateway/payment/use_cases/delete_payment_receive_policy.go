package use_cases

import (
	"context"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	access_helpers "github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"

	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/payment/services/interfaces"
)

type DeletePaymentReceivePolicy struct {
	paymentReceivePolicyClient gateway_interfaces.PaymentReceivePolicyClientInterface
}

func NewDeletePaymentReceivePolicy(
	paymentReceivePolicyClient gateway_interfaces.PaymentReceivePolicyClientInterface,
) *DeletePaymentReceivePolicy {
	return &DeletePaymentReceivePolicy{paymentReceivePolicyClient: paymentReceivePolicyClient}
}

func (u *DeletePaymentReceivePolicy) Execute(ctx context.Context) error {
	if err := access_helpers.RequirePermission(ctx, access.ScopePayments, access.LevelWrite); err != nil {
		return err
	}
	return u.paymentReceivePolicyClient.Delete(ctx)
}
