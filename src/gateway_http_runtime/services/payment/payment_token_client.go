package payment

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/helpers"
)

type HttpPaymentTokenClient struct {
	client clients.ClientWithResponsesInterface
}

func NewHttpPaymentTokenClient(client clients.ClientWithResponsesInterface) *HttpPaymentTokenClient {
	return &HttpPaymentTokenClient{client: client}
}

func (c *HttpPaymentTokenClient) Get(
	ctx context.Context,
	network string,
	asset string,
) (*models.ExternalPaymentTokenPayload, error) {
	resp, err := c.client.GetInternalConfigPaymentTokensWithResponse(ctx, &clients.GetInternalConfigPaymentTokensParams{
		Network: network,
		Asset:   asset,
	})
	if err != nil {
		return nil, helpers.MapRuntimeError(err)
	}
	var payload models.ExternalPaymentTokenPayload
	if err := helpers.DecodeAndMapRuntimeResponse(resp.HTTPResponse, resp.Body, &payload, nil); err != nil {
		return nil, err
	}
	return &payload, nil
}
