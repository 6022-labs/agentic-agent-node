package identity

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const GetAgentRegistrationToolName = "get_agent_registration"

type GetAgentRegistrationArgs struct{}

type GetAgentRegistrationTool struct {
	getAgentRegistration *use_cases.GetAgentRegistration
	toolResultWriter     *services.ToolResultWriter
}

func NewGetAgentRegistrationTool(
	getAgentRegistration *use_cases.GetAgentRegistration,
	toolResultWriter *services.ToolResultWriter,
) *GetAgentRegistrationTool {
	return &GetAgentRegistrationTool{
		getAgentRegistration: getAgentRegistration,
		toolResultWriter:     toolResultWriter,
	}
}

func (t *GetAgentRegistrationTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        GetAgentRegistrationToolName,
		Description: "Read the agent's registration draft, its mint and ENS status, and the ENS records to publish.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *GetAgentRegistrationTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ GetAgentRegistrationArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.getAgentRegistration.Execute(ctx)
	return t.toolResultWriter.Write(GetAgentRegistrationToolName, response, err), nil, nil
}
