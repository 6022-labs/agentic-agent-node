package payment

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const DeletePaymentReceiveRuleToolName = "delete_payment_receive_rule"

type DeletePaymentReceiveRuleArgs struct {
	Id string `json:"id" jsonschema:"rule id (see list_payment_receive_rules)"`
}

type DeletePaymentReceiveRuleTool struct {
	deletePaymentReceiveRule *use_cases.DeletePaymentReceiveRule
	toolArgumentDecoder      *services.ToolArgumentDecoder
	toolResultWriter         *services.ToolResultWriter
}

func NewDeletePaymentReceiveRuleTool(
	deletePaymentReceiveRule *use_cases.DeletePaymentReceiveRule,
	toolArgumentDecoder *services.ToolArgumentDecoder,
	toolResultWriter *services.ToolResultWriter,
) *DeletePaymentReceiveRuleTool {
	return &DeletePaymentReceiveRuleTool{
		deletePaymentReceiveRule: deletePaymentReceiveRule,
		toolArgumentDecoder:      toolArgumentDecoder,
		toolResultWriter:         toolResultWriter,
	}
}

func (t *DeletePaymentReceiveRuleTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        DeletePaymentReceiveRuleToolName,
		Description: "Delete a pricing rule; callers can no longer pay with its token.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *DeletePaymentReceiveRuleTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args DeletePaymentReceiveRuleArgs,
) (*mcp.CallToolResult, any, error) {
	id, err := t.toolArgumentDecoder.Uuid("id", args.Id)
	if err != nil {
		return t.toolResultWriter.WriteError(DeletePaymentReceiveRuleToolName, err), nil, nil
	}
	err = t.deletePaymentReceiveRule.Execute(ctx, &requests.DeletePaymentReceiveRuleRequest{Id: id})
	return t.toolResultWriter.Write(DeletePaymentReceiveRuleToolName, map[string]bool{"deleted": true}, err), nil, nil
}
