package access

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const ListAccessGrantsToolName = "list_access_grants"

type ListAccessGrantsArgs struct{}

type ListAccessGrantsTool struct {
	listAccessGrants *use_cases.ListAccessGrants
	toolResultWriter *services.ToolResultWriter
}

func NewListAccessGrantsTool(
	listAccessGrants *use_cases.ListAccessGrants,
	toolResultWriter *services.ToolResultWriter,
) *ListAccessGrantsTool {
	return &ListAccessGrantsTool{
		listAccessGrants: listAccessGrants,
		toolResultWriter: toolResultWriter,
	}
}

func (t *ListAccessGrantsTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        ListAccessGrantsToolName,
		Description: "List the wallets and API keys that can manage the agent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *ListAccessGrantsTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ ListAccessGrantsArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.listAccessGrants.Execute(ctx)
	return t.toolResultWriter.Write(ListAccessGrantsToolName, response, err), nil, nil
}
