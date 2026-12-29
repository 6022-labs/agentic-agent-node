package access

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const DeleteAccessGrantToolName = "delete_access_grant"

type DeleteAccessGrantArgs struct {
	Id string `json:"id" jsonschema:"grant id (see list_access_grants)"`
}

type DeleteAccessGrantTool struct {
	deleteAccessGrant   *use_cases.DeleteAccessGrant
	toolArgumentDecoder *services.ToolArgumentDecoder
	toolResultWriter    *services.ToolResultWriter
}

func NewDeleteAccessGrantTool(
	deleteAccessGrant *use_cases.DeleteAccessGrant,
	toolArgumentDecoder *services.ToolArgumentDecoder,
	toolResultWriter *services.ToolResultWriter,
) *DeleteAccessGrantTool {
	return &DeleteAccessGrantTool{
		deleteAccessGrant:   deleteAccessGrant,
		toolArgumentDecoder: toolArgumentDecoder,
		toolResultWriter:    toolResultWriter,
	}
}

func (t *DeleteAccessGrantTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        DeleteAccessGrantToolName,
		Description: "Remove a wallet's or API key's access to the agent, at once.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *DeleteAccessGrantTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args DeleteAccessGrantArgs,
) (*mcp.CallToolResult, any, error) {
	id, err := t.toolArgumentDecoder.Uuid("id", args.Id)
	if err != nil {
		return t.toolResultWriter.WriteError(DeleteAccessGrantToolName, err), nil, nil
	}
	err = t.deleteAccessGrant.Execute(ctx, &requests.DeleteAccessGrantRequest{Id: id})
	return t.toolResultWriter.Write(DeleteAccessGrantToolName, map[string]bool{"deleted": true}, err), nil, nil
}
