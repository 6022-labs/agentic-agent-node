package payment

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const GetPaymentTokenToolName = "get_payment_token"

type GetPaymentTokenArgs struct {
	Network string `json:"network" jsonschema:"CAIP-2 network, e.g. eip155:80002"`
	Asset   string `json:"asset"   jsonschema:"ERC-20 contract address"`
}

type GetPaymentTokenTool struct {
	getPaymentToken  *use_cases.GetPaymentToken
	toolResultWriter *services.ToolResultWriter
}

func NewGetPaymentTokenTool(
	getPaymentToken *use_cases.GetPaymentToken,
	toolResultWriter *services.ToolResultWriter,
) *GetPaymentTokenTool {
	return &GetPaymentTokenTool{
		getPaymentToken:  getPaymentToken,
		toolResultWriter: toolResultWriter,
	}
}

func (t *GetPaymentTokenTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        GetPaymentTokenToolName,
		Description: "Read an ERC-20 token from the chain before pricing or spending in it.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *GetPaymentTokenTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args GetPaymentTokenArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.getPaymentToken.Execute(ctx, &requests.GetPaymentTokenRequest{
		Network: args.Network,
		Asset:   args.Asset,
	})
	return t.toolResultWriter.Write(GetPaymentTokenToolName, response, err), nil, nil
}
