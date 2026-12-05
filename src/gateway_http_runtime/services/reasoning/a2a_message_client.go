package reasoning

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/helpers"
	"github.com/samber/lo"
)

type HttpA2AMessageClient struct {
	client clients.ClientWithResponsesInterface
}

func NewHttpA2AMessageClient(client clients.ClientWithResponsesInterface) *HttpA2AMessageClient {
	return &HttpA2AMessageClient{client: client}
}

func (c *HttpA2AMessageClient) Send(
	ctx context.Context,
	payload *models.ExternalA2AMessagePayload,
) (*models.ExternalA2AMessageResultPayload, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.PostInternalA2aWithBodyWithResponse(
		ctx,
		&clients.PostInternalA2aParams{A2AVersion: lo.EmptyableToPtr(payload.Version)},
		helpers.JsonContentType,
		bytes.NewReader(encoded),
	)
	if err != nil {
		return nil, helpers.MapRuntimeError(err)
	}
	var result models.ExternalA2AMessageResultPayload
	if err := helpers.DecodeAndMapRuntimeResponse(resp.HTTPResponse, resp.Body, &result, nil); err != nil {
		return nil, err
	}
	return &result, nil
}
