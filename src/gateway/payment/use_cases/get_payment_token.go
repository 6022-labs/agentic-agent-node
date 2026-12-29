package use_cases

import (
	"context"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	access_helpers "github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"

	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/responses"
)

type GetPaymentToken struct {
	paymentTokenClient gateway_interfaces.PaymentTokenClientInterface
}

func NewGetPaymentToken(paymentTokenClient gateway_interfaces.PaymentTokenClientInterface) *GetPaymentToken {
	return &GetPaymentToken{paymentTokenClient: paymentTokenClient}
}

func (u *GetPaymentToken) Execute(
	ctx context.Context,
	req *requests.GetPaymentTokenRequest,
) (*responses.PaymentTokenResponse, error) {
	if err := access_helpers.RequirePermission(ctx, access.ScopePayments, access.LevelRead); err != nil {
		return nil, err
	}
	payload, err := u.paymentTokenClient.Get(ctx, req.Network, req.Asset)
	if err != nil {
		return nil, err
	}
	return responses.ToPaymentTokenResponse(payload), nil
}
