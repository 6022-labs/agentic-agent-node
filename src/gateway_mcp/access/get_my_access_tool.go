package access

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const GetMyAccessToolName = "get_my_access"

type GetMyAccessArgs struct{}

type GetMyAccessTool struct {
	getMyAccess      *use_cases.GetMyAccess
	toolResultWriter *services.ToolResultWriter
}

func NewGetMyAccessTool(
	getMyAccess *use_cases.GetMyAccess,
	toolResultWriter *services.ToolResultWriter,
) *GetMyAccessTool {
	return &GetMyAccessTool{
		getMyAccess:      getMyAccess,
		toolResultWriter: toolResultWriter,
	}
}

func (t *GetMyAccessTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        GetMyAccessToolName,
		Description: "Show what you may read and change on this agent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *GetMyAccessTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ GetMyAccessArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.getMyAccess.Execute(ctx)
	return t.toolResultWriter.Write(GetMyAccessToolName, response, err), nil, nil
}
