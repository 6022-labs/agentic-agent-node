package identity

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const CheckAgentMintToolName = "check_agent_mint"

type CheckAgentMintArgs struct{}

type CheckAgentMintTool struct {
	checkAgentMint   *use_cases.CheckAgentMint
	toolResultWriter *services.ToolResultWriter
}

func NewCheckAgentMintTool(
	checkAgentMint *use_cases.CheckAgentMint,
	toolResultWriter *services.ToolResultWriter,
) *CheckAgentMintTool {
	return &CheckAgentMintTool{
		checkAgentMint:   checkAgentMint,
		toolResultWriter: toolResultWriter,
	}
}

func (t *CheckAgentMintTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        CheckAgentMintToolName,
		Description: "Reconcile the agent's mint status from the chain; it sends no transaction.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(false)},
	}, t.handle)
}

func (t *CheckAgentMintTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ CheckAgentMintArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.checkAgentMint.Execute(ctx)
	return t.toolResultWriter.Write(CheckAgentMintToolName, response, err), nil, nil
}
