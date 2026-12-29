package reasoning

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const ListMcpConnectionsToolName = "list_mcp_connections"

type ListMcpConnectionsArgs struct{}

type ListMcpConnectionsTool struct {
	listMcpConnections *use_cases.ListMcpConnections
	toolResultWriter   *services.ToolResultWriter
}

func NewListMcpConnectionsTool(
	listMcpConnections *use_cases.ListMcpConnections,
	toolResultWriter *services.ToolResultWriter,
) *ListMcpConnectionsTool {
	return &ListMcpConnectionsTool{
		listMcpConnections: listMcpConnections,
		toolResultWriter:   toolResultWriter,
	}
}

func (t *ListMcpConnectionsTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        ListMcpConnectionsToolName,
		Description: "List the MCP servers the agent uses. Auth headers are listed by name only.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *ListMcpConnectionsTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ ListMcpConnectionsArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.listMcpConnections.Execute(ctx)
	return t.toolResultWriter.Write(ListMcpConnectionsToolName, response, err), nil, nil
}
