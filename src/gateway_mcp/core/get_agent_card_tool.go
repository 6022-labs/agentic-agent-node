package core

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/core/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const GetAgentCardToolName = "get_agent_card"

type GetAgentCardArgs struct{}

type GetAgentCardTool struct {
	getWellKnownAgentCard *use_cases.GetWellKnownAgentCard
	toolResultWriter      *services.ToolResultWriter
}

func NewGetAgentCardTool(
	getWellKnownAgentCard *use_cases.GetWellKnownAgentCard,
	toolResultWriter *services.ToolResultWriter,
) *GetAgentCardTool {
	return &GetAgentCardTool{
		getWellKnownAgentCard: getWellKnownAgentCard,
		toolResultWriter:      toolResultWriter,
	}
}

func (t *GetAgentCardTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        GetAgentCardToolName,
		Description: "Read the public A2A agent card the node publishes.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *GetAgentCardTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ GetAgentCardArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.getWellKnownAgentCard.Execute(ctx)
	return t.toolResultWriter.Write(GetAgentCardToolName, response, err), nil, nil
}
