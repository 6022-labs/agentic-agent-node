package reasoning

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const GetLlmConfigToolName = "get_llm_config"

type GetLlmConfigArgs struct{}

type GetLlmConfigTool struct {
	getLlmConfig     *use_cases.GetLlmConfig
	toolResultWriter *services.ToolResultWriter
}

func NewGetLlmConfigTool(
	getLlmConfig *use_cases.GetLlmConfig,
	toolResultWriter *services.ToolResultWriter,
) *GetLlmConfigTool {
	return &GetLlmConfigTool{
		getLlmConfig:     getLlmConfig,
		toolResultWriter: toolResultWriter,
	}
}

func (t *GetLlmConfigTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: GetLlmConfigToolName,
		Description: "Read the agent's LLM connection (provider, model, base url). The api key is never " +
			"returned.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *GetLlmConfigTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ GetLlmConfigArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.getLlmConfig.Execute(ctx)
	return t.toolResultWriter.Write(GetLlmConfigToolName, response, err), nil, nil
}
