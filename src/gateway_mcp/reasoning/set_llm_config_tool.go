package reasoning

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const SetLlmConfigToolName = "set_llm_config"

type SetLlmConfigArgs struct {
	Provider string `json:"provider"          jsonschema:"x_ai, mistral_ai, openai, libert_ai, ollama, deepseek, anthropic or aws.bedrock"`
	Model    string `json:"model"             jsonschema:"model id as the provider names it"`
	ApiKey   string `json:"apiKey,omitempty"  jsonschema:"write-only key; empty uses the stored key of the same provider and aws.bedrock endpoint, and must stay empty for ollama"`
	BaseUrl  string `json:"baseUrl,omitempty" jsonschema:"endpoint, required for ollama and aws.bedrock, unused by the others"`
}

type SetLlmConfigTool struct {
	setLlmConfig     *use_cases.SetLlmConfig
	toolResultWriter *services.ToolResultWriter
}

func NewSetLlmConfigTool(
	setLlmConfig *use_cases.SetLlmConfig,
	toolResultWriter *services.ToolResultWriter,
) *SetLlmConfigTool {
	return &SetLlmConfigTool{
		setLlmConfig:     setLlmConfig,
		toolResultWriter: toolResultWriter,
	}
}

func (t *SetLlmConfigTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        SetLlmConfigToolName,
		Description: "Set the LLM connection the agent answers with, replacing the current one.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *SetLlmConfigTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args SetLlmConfigArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.setLlmConfig.Execute(ctx, &requests.SetLlmConfigRequest{
		Provider: args.Provider,
		Model:    args.Model,
		ApiKey:   args.ApiKey,
		BaseUrl:  args.BaseUrl,
	})
	return t.toolResultWriter.Write(SetLlmConfigToolName, response, err), nil, nil
}
