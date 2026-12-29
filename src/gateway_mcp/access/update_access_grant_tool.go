package access

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const UpdateAccessGrantToolName = "update_access_grant"

type UpdateAccessGrantArgs struct {
	Id          string             `json:"id"          jsonschema:"grant id (see list_access_grants)"`
	Name        string             `json:"name"        jsonschema:"label shown in the list"`
	Permissions access.Permissions `json:"permissions" jsonschema:"scope to level; scopes: identity, llm, tools, memory, payments, access; levels: read, write (includes read)"`
}

type UpdateAccessGrantTool struct {
	updateAccessGrant   *use_cases.UpdateAccessGrant
	toolArgumentDecoder *services.ToolArgumentDecoder
	toolResultWriter    *services.ToolResultWriter
}

func NewUpdateAccessGrantTool(
	updateAccessGrant *use_cases.UpdateAccessGrant,
	toolArgumentDecoder *services.ToolArgumentDecoder,
	toolResultWriter *services.ToolResultWriter,
) *UpdateAccessGrantTool {
	return &UpdateAccessGrantTool{
		updateAccessGrant:   updateAccessGrant,
		toolArgumentDecoder: toolArgumentDecoder,
		toolResultWriter:    toolResultWriter,
	}
}

func (t *UpdateAccessGrantTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        UpdateAccessGrantToolName,
		Description: "Replace the name and permissions of a wallet's or API key's access. The expiry cannot change.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *UpdateAccessGrantTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args UpdateAccessGrantArgs,
) (*mcp.CallToolResult, any, error) {
	id, err := t.toolArgumentDecoder.Uuid("id", args.Id)
	if err != nil {
		return t.toolResultWriter.WriteError(UpdateAccessGrantToolName, err), nil, nil
	}
	response, err := t.updateAccessGrant.Execute(ctx, &requests.UpdateAccessGrantRequest{
		AccessGrantFieldsRequest: requests.AccessGrantFieldsRequest{
			Name:        args.Name,
			Permissions: args.Permissions,
		},
		Id: id,
	})
	return t.toolResultWriter.Write(UpdateAccessGrantToolName, response, err), nil, nil
}
