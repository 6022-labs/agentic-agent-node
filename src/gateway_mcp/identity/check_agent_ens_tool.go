package identity

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const CheckAgentEnsToolName = "check_agent_ens"

type CheckAgentEnsArgs struct{}

type CheckAgentEnsTool struct {
	checkAgentEns    *use_cases.CheckAgentEns
	toolResultWriter *services.ToolResultWriter
}

func NewCheckAgentEnsTool(
	checkAgentEns *use_cases.CheckAgentEns,
	toolResultWriter *services.ToolResultWriter,
) *CheckAgentEnsTool {
	return &CheckAgentEnsTool{
		checkAgentEns:    checkAgentEns,
		toolResultWriter: toolResultWriter,
	}
}

func (t *CheckAgentEnsTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        CheckAgentEnsToolName,
		Description: "Reconcile the agent's ENS status from the chain; it sends no transaction.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(false)},
	}, t.handle)
}

func (t *CheckAgentEnsTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ CheckAgentEnsArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.checkAgentEns.Execute(ctx)
	return t.toolResultWriter.Write(CheckAgentEnsToolName, response, err), nil, nil
}
