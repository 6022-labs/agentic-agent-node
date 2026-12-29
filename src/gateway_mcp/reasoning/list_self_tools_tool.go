package reasoning

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const ListSelfToolsToolName = "list_self_tools"

type ListSelfToolsArgs struct{}

type ListSelfToolsTool struct {
	listSelfTools    *use_cases.ListSelfTools
	toolResultWriter *services.ToolResultWriter
}

func NewListSelfToolsTool(
	listSelfTools *use_cases.ListSelfTools,
	toolResultWriter *services.ToolResultWriter,
) *ListSelfToolsTool {
	return &ListSelfToolsTool{
		listSelfTools:    listSelfTools,
		toolResultWriter: toolResultWriter,
	}
}

func (t *ListSelfToolsTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        ListSelfToolsToolName,
		Description: "List the agent's built-in tools and whether each is enabled.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *ListSelfToolsTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ ListSelfToolsArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.listSelfTools.Execute(ctx)
	return t.toolResultWriter.Write(ListSelfToolsToolName, response, err), nil, nil
}
