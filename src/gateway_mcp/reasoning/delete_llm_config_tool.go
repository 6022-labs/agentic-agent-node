package reasoning

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const DeleteLlmConfigToolName = "delete_llm_config"

type DeleteLlmConfigArgs struct{}

type DeleteLlmConfigTool struct {
	deleteLlmConfig  *use_cases.DeleteLlmConfig
	toolResultWriter *services.ToolResultWriter
}

func NewDeleteLlmConfigTool(
	deleteLlmConfig *use_cases.DeleteLlmConfig,
	toolResultWriter *services.ToolResultWriter,
) *DeleteLlmConfigTool {
	return &DeleteLlmConfigTool{
		deleteLlmConfig:  deleteLlmConfig,
		toolResultWriter: toolResultWriter,
	}
}

func (t *DeleteLlmConfigTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        DeleteLlmConfigToolName,
		Description: "Delete the agent's LLM connection; it cannot answer until a new one is set.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *DeleteLlmConfigTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ DeleteLlmConfigArgs,
) (*mcp.CallToolResult, any, error) {
	err := t.deleteLlmConfig.Execute(ctx)
	return t.toolResultWriter.Write(DeleteLlmConfigToolName, map[string]bool{"deleted": true}, err), nil, nil
}
