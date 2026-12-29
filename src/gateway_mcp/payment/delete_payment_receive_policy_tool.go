package payment

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const DeletePaymentReceivePolicyToolName = "delete_payment_receive_policy"

type DeletePaymentReceivePolicyArgs struct{}

type DeletePaymentReceivePolicyTool struct {
	deletePaymentReceivePolicy *use_cases.DeletePaymentReceivePolicy
	toolResultWriter           *services.ToolResultWriter
}

func NewDeletePaymentReceivePolicyTool(
	deletePaymentReceivePolicy *use_cases.DeletePaymentReceivePolicy,
	toolResultWriter *services.ToolResultWriter,
) *DeletePaymentReceivePolicyTool {
	return &DeletePaymentReceivePolicyTool{
		deletePaymentReceivePolicy: deletePaymentReceivePolicy,
		toolResultWriter:           toolResultWriter,
	}
}

func (t *DeletePaymentReceivePolicyTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: DeletePaymentReceivePolicyToolName,
		Description: "Reset what callers pay: every pricing rule and price is removed; a free rule for the " +
			"agent's wallet and its owner is created again on next access.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *DeletePaymentReceivePolicyTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ DeletePaymentReceivePolicyArgs,
) (*mcp.CallToolResult, any, error) {
	err := t.deletePaymentReceivePolicy.Execute(ctx)
	return t.toolResultWriter.Write(DeletePaymentReceivePolicyToolName, map[string]bool{"deleted": true}, err), nil, nil
}
