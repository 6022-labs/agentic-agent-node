package identity

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const GetAgentSoulToolName = "get_agent_soul"

type GetAgentSoulArgs struct{}

type GetAgentSoulTool struct {
	getAgentSoul     *use_cases.GetAgentSoul
	toolResultWriter *services.ToolResultWriter
}

func NewGetAgentSoulTool(
	getAgentSoul *use_cases.GetAgentSoul,
	toolResultWriter *services.ToolResultWriter,
) *GetAgentSoulTool {
	return &GetAgentSoulTool{
		getAgentSoul:     getAgentSoul,
		toolResultWriter: toolResultWriter,
	}
}

func (t *GetAgentSoulTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        GetAgentSoulToolName,
		Description: "Read the agent's soul: the identity text built from its on-chain profile.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *GetAgentSoulTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ GetAgentSoulArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.getAgentSoul.Execute(ctx)
	return t.toolResultWriter.Write(GetAgentSoulToolName, response, err), nil, nil
}
