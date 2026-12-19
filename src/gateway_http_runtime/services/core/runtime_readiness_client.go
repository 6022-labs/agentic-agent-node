package core

import (
	"context"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/helpers"
)

// readinessTimeout keeps probes of a stuck runtime from piling up.
const readinessTimeout = 2 * time.Second

type HttpRuntimeReadinessClient struct {
	client clients.ClientWithResponsesInterface
}

func NewHttpRuntimeReadinessClient(client clients.ClientWithResponsesInterface) *HttpRuntimeReadinessClient {
	return &HttpRuntimeReadinessClient{client: client}
}

func (c *HttpRuntimeReadinessClient) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, readinessTimeout)
	defer cancel()

	resp, err := c.client.GetInternalReadyWithResponse(ctx)
	if err != nil {
		return helpers.MapRuntimeError(err)
	}
	return helpers.DecodeAndMapRuntimeResponse(resp.HTTPResponse, resp.Body, nil, nil)
}
