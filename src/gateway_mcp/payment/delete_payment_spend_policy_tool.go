package payment

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const DeletePaymentSpendPolicyToolName = "delete_payment_spend_policy"

type DeletePaymentSpendPolicyArgs struct{}

type DeletePaymentSpendPolicyTool struct {
	deletePaymentSpendPolicy *use_cases.DeletePaymentSpendPolicy
	toolResultWriter         *services.ToolResultWriter
}

func NewDeletePaymentSpendPolicyTool(
	deletePaymentSpendPolicy *use_cases.DeletePaymentSpendPolicy,
	toolResultWriter *services.ToolResultWriter,
) *DeletePaymentSpendPolicyTool {
	return &DeletePaymentSpendPolicyTool{
		deletePaymentSpendPolicy: deletePaymentSpendPolicy,
		toolResultWriter:         toolResultWriter,
	}
}

func (t *DeletePaymentSpendPolicyTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: DeletePaymentSpendPolicyToolName,
		Description: "Reset what the agent may spend: every spend rule and allowed payee is removed, so it can " +
			"pay nobody until both are set again.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *DeletePaymentSpendPolicyTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ DeletePaymentSpendPolicyArgs,
) (*mcp.CallToolResult, any, error) {
	err := t.deletePaymentSpendPolicy.Execute(ctx)
	return t.toolResultWriter.Write(DeletePaymentSpendPolicyToolName, map[string]bool{"deleted": true}, err), nil, nil
}
