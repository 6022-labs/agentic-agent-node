package identity

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const SelfRegisterAgentToolName = "self_register_agent"

type SelfRegisterAgentArgs struct{}

type SelfRegisterAgentTool struct {
	selfRegisterAgent *use_cases.SelfRegisterAgent
	toolResultWriter  *services.ToolResultWriter
}

func NewSelfRegisterAgentTool(
	selfRegisterAgent *use_cases.SelfRegisterAgent,
	toolResultWriter *services.ToolResultWriter,
) *SelfRegisterAgentTool {
	return &SelfRegisterAgentTool{
		selfRegisterAgent: selfRegisterAgent,
		toolResultWriter:  toolResultWriter,
	}
}

func (t *SelfRegisterAgentTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: SelfRegisterAgentToolName,
		Description: "Make the agent mint its saved draft and publish its ENS records. Sends irreversible on-chain " +
			"transactions paid by the agent's wallet. In a moderated collection it may only create a mint " +
			"proposal (proposalId set, mint not confirmed): calling it again pays for a second one, so " +
			"wait until check_agent_mint confirms the mint, then call it once more to publish ENS.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *SelfRegisterAgentTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ SelfRegisterAgentArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.selfRegisterAgent.Execute(ctx)
	return t.toolResultWriter.Write(SelfRegisterAgentToolName, response, err), nil, nil
}
