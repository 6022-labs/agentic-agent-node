package payment

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const GetPaymentSpendPolicyToolName = "get_payment_spend_policy"

type GetPaymentSpendPolicyArgs struct{}

type GetPaymentSpendPolicyTool struct {
	getPaymentSpendPolicy *use_cases.GetPaymentSpendPolicy
	toolResultWriter      *services.ToolResultWriter
}

func NewGetPaymentSpendPolicyTool(
	getPaymentSpendPolicy *use_cases.GetPaymentSpendPolicy,
	toolResultWriter *services.ToolResultWriter,
) *GetPaymentSpendPolicyTool {
	return &GetPaymentSpendPolicyTool{
		getPaymentSpendPolicy: getPaymentSpendPolicy,
		toolResultWriter:      toolResultWriter,
	}
}

func (t *GetPaymentSpendPolicyTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        GetPaymentSpendPolicyToolName,
		Description: "Read the payees the agent may pay, whatever the token.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *GetPaymentSpendPolicyTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ GetPaymentSpendPolicyArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.getPaymentSpendPolicy.Execute(ctx)
	return t.toolResultWriter.Write(GetPaymentSpendPolicyToolName, response, err), nil, nil
}
