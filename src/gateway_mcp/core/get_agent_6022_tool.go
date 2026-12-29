package core

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/core/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const GetAgent6022ToolName = "get_agent_6022"

type GetAgent6022Args struct{}

type GetAgent6022Tool struct {
	getWellKnownAgent6022 *use_cases.GetWellKnownAgent6022
	toolResultWriter      *services.ToolResultWriter
}

func NewGetAgent6022Tool(
	getWellKnownAgent6022 *use_cases.GetWellKnownAgent6022,
	toolResultWriter *services.ToolResultWriter,
) *GetAgent6022Tool {
	return &GetAgent6022Tool{
		getWellKnownAgent6022: getWellKnownAgent6022,
		toolResultWriter:      toolResultWriter,
	}
}

func (t *GetAgent6022Tool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        GetAgent6022ToolName,
		Description: "Read the public 6022 identity document the node publishes.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *GetAgent6022Tool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ GetAgent6022Args,
) (*mcp.CallToolResult, any, error) {
	response, err := t.getWellKnownAgent6022.Execute(ctx)
	return t.toolResultWriter.Write(GetAgent6022ToolName, response, err), nil, nil
}
