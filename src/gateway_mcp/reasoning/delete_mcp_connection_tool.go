package reasoning

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const DeleteMcpConnectionToolName = "delete_mcp_connection"

type DeleteMcpConnectionArgs struct {
	Id string `json:"id" jsonschema:"connection id (see list_mcp_connections)"`
}

type DeleteMcpConnectionTool struct {
	deleteMcpConnection *use_cases.DeleteMcpConnection
	toolArgumentDecoder *services.ToolArgumentDecoder
	toolResultWriter    *services.ToolResultWriter
}

func NewDeleteMcpConnectionTool(
	deleteMcpConnection *use_cases.DeleteMcpConnection,
	toolArgumentDecoder *services.ToolArgumentDecoder,
	toolResultWriter *services.ToolResultWriter,
) *DeleteMcpConnectionTool {
	return &DeleteMcpConnectionTool{
		deleteMcpConnection: deleteMcpConnection,
		toolArgumentDecoder: toolArgumentDecoder,
		toolResultWriter:    toolResultWriter,
	}
}

func (t *DeleteMcpConnectionTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        DeleteMcpConnectionToolName,
		Description: "Disconnect the agent from an MCP server.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *DeleteMcpConnectionTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args DeleteMcpConnectionArgs,
) (*mcp.CallToolResult, any, error) {
	id, err := t.toolArgumentDecoder.Uuid("id", args.Id)
	if err != nil {
		return t.toolResultWriter.WriteError(DeleteMcpConnectionToolName, err), nil, nil
	}
	err = t.deleteMcpConnection.Execute(ctx, &requests.DeleteMcpConnectionRequest{Id: id})
	return t.toolResultWriter.Write(DeleteMcpConnectionToolName, map[string]bool{"deleted": true}, err), nil, nil
}
