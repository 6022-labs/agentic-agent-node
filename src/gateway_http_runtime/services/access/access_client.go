package access

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/6022-labs/agentic-agent-node/src/gateway/access/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/helpers"
	"github.com/google/uuid"
)

type HttpAccessClient struct {
	client clients.ClientWithResponsesInterface
}

func NewHttpAccessClient(client clients.ClientWithResponsesInterface) *HttpAccessClient {
	return &HttpAccessClient{client: client}
}

func (c *HttpAccessClient) GetCallerAccess(
	ctx context.Context,
	payload *models.ExternalGetCallerAccessPayload,
) (*models.ExternalCallerAccessPayload, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.PostInternalAccessCallerWithBodyWithResponse(
		ctx,
		helpers.JsonContentType,
		bytes.NewReader(encoded),
	)
	if err != nil {
		return nil, helpers.MapRuntimeError(err)
	}
	var resolved models.ExternalCallerAccessPayload
	if err := helpers.DecodeAndMapRuntimeResponse(resp.HTTPResponse, resp.Body, &resolved, nil); err != nil {
		return nil, err
	}
	return &resolved, nil
}

func (c *HttpAccessClient) ListGrants(ctx context.Context) (*models.ExternalAccessGrantListPayload, error) {
	resp, err := c.client.GetInternalAccessGrantsWithResponse(ctx)
	if err != nil {
		return nil, helpers.MapRuntimeError(err)
	}
	var grants models.ExternalAccessGrantListPayload
	if err := helpers.DecodeAndMapRuntimeResponse(resp.HTTPResponse, resp.Body, &grants, nil); err != nil {
		return nil, err
	}
	return &grants, nil
}

func (c *HttpAccessClient) CreateGrant(
	ctx context.Context,
	payload *models.ExternalSaveAccessGrantPayload,
) (*models.ExternalCreatedAccessGrantPayload, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.PostInternalAccessGrantsWithBodyWithResponse(
		ctx,
		helpers.JsonContentType,
		bytes.NewReader(encoded),
	)
	if err != nil {
		return nil, helpers.MapRuntimeError(err)
	}
	var created models.ExternalCreatedAccessGrantPayload
	if err := helpers.DecodeAndMapRuntimeResponse(resp.HTTPResponse, resp.Body, &created, nil); err != nil {
		return nil, err
	}
	return &created, nil
}

func (c *HttpAccessClient) UpdateGrant(
	ctx context.Context,
	id uuid.UUID,
	payload *models.ExternalSaveAccessGrantPayload,
) (*models.ExternalAccessGrantPayload, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.PutInternalAccessGrantsIdWithBodyWithResponse(
		ctx,
		id.String(),
		helpers.JsonContentType,
		bytes.NewReader(encoded),
	)
	if err != nil {
		return nil, helpers.MapRuntimeError(err)
	}
	var updated models.ExternalAccessGrantPayload
	if err := helpers.DecodeAndMapRuntimeResponse(resp.HTTPResponse, resp.Body, &updated, nil); err != nil {
		return nil, err
	}
	return &updated, nil
}

func (c *HttpAccessClient) DeleteGrant(ctx context.Context, id uuid.UUID) error {
	resp, err := c.client.DeleteInternalAccessGrantsIdWithResponse(ctx, id.String())
	if err != nil {
		return helpers.MapRuntimeError(err)
	}
	return helpers.DecodeAndMapRuntimeResponse(resp.HTTPResponse, resp.Body, nil, nil)
}
