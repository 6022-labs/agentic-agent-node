package reasoning

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const GetAgentGuidanceToolName = "get_agent_guidance"

type GetAgentGuidanceArgs struct{}

type GetAgentGuidanceTool struct {
	getAgentGuidance *use_cases.GetAgentGuidance
	toolResultWriter *services.ToolResultWriter
}

func NewGetAgentGuidanceTool(
	getAgentGuidance *use_cases.GetAgentGuidance,
	toolResultWriter *services.ToolResultWriter,
) *GetAgentGuidanceTool {
	return &GetAgentGuidanceTool{
		getAgentGuidance: getAgentGuidance,
		toolResultWriter: toolResultWriter,
	}
}

func (t *GetAgentGuidanceTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        GetAgentGuidanceToolName,
		Description: "Read the owner guidance added to the agent's system prompt.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *GetAgentGuidanceTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ GetAgentGuidanceArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.getAgentGuidance.Execute(ctx)
	return t.toolResultWriter.Write(GetAgentGuidanceToolName, response, err), nil, nil
}
