package reasoning

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const SetAgentGuidanceToolName = "set_agent_guidance"

type SetAgentGuidanceArgs struct {
	Content string `json:"content" jsonschema:"the full new guidance; empty for none"`
}

type SetAgentGuidanceTool struct {
	setAgentGuidance *use_cases.SetAgentGuidance
	toolResultWriter *services.ToolResultWriter
}

func NewSetAgentGuidanceTool(
	setAgentGuidance *use_cases.SetAgentGuidance,
	toolResultWriter *services.ToolResultWriter,
) *SetAgentGuidanceTool {
	return &SetAgentGuidanceTool{
		setAgentGuidance: setAgentGuidance,
		toolResultWriter: toolResultWriter,
	}
}

func (t *SetAgentGuidanceTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        SetAgentGuidanceToolName,
		Description: "Replace the owner guidance added to the agent's system prompt, from its next turn.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *SetAgentGuidanceTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args SetAgentGuidanceArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.setAgentGuidance.Execute(ctx, &requests.SetAgentGuidanceRequest{Content: args.Content})
	return t.toolResultWriter.Write(SetAgentGuidanceToolName, response, err), nil, nil
}
