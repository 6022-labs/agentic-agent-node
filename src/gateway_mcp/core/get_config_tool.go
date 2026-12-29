package core

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/core/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const GetConfigToolName = "get_config"

type GetConfigArgs struct{}

type GetConfigTool struct {
	getConfig        *use_cases.GetConfig
	toolResultWriter *services.ToolResultWriter
}

func NewGetConfigTool(
	getConfig *use_cases.GetConfig,
	toolResultWriter *services.ToolResultWriter,
) *GetConfigTool {
	return &GetConfigTool{
		getConfig:        getConfig,
		toolResultWriter: toolResultWriter,
	}
}

func (t *GetConfigTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: GetConfigToolName,
		Description: "Read the node's chains (contract addresses, whether agents can be minted, x402 " +
			"facilitator network) and IPFS gateways.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *GetConfigTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ GetConfigArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.getConfig.Execute(ctx)
	return t.toolResultWriter.Write(GetConfigToolName, response, err), nil, nil
}
