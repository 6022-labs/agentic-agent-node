package payment

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const GetPaymentReceivePolicyToolName = "get_payment_receive_policy"

type GetPaymentReceivePolicyArgs struct{}

type GetPaymentReceivePolicyTool struct {
	getPaymentReceivePolicy *use_cases.GetPaymentReceivePolicy
	toolResultWriter        *services.ToolResultWriter
}

func NewGetPaymentReceivePolicyTool(
	getPaymentReceivePolicy *use_cases.GetPaymentReceivePolicy,
	toolResultWriter *services.ToolResultWriter,
) *GetPaymentReceivePolicyTool {
	return &GetPaymentReceivePolicyTool{
		getPaymentReceivePolicy: getPaymentReceivePolicy,
		toolResultWriter:        toolResultWriter,
	}
}

func (t *GetPaymentReceivePolicyTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: GetPaymentReceivePolicyToolName,
		Description: "Read the agent's receiving wallet (agentWalletAddress, the usual payTo). Prices are in " +
			"list_payment_receive_rules.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *GetPaymentReceivePolicyTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ GetPaymentReceivePolicyArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.getPaymentReceivePolicy.Execute(ctx)
	return t.toolResultWriter.Write(GetPaymentReceivePolicyToolName, response, err), nil, nil
}
