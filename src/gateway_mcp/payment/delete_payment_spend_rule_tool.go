package payment

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const DeletePaymentSpendRuleToolName = "delete_payment_spend_rule"

type DeletePaymentSpendRuleArgs struct {
	Id string `json:"id" jsonschema:"rule id (see list_payment_spend_rules)"`
}

type DeletePaymentSpendRuleTool struct {
	deletePaymentSpendRule *use_cases.DeletePaymentSpendRule
	toolArgumentDecoder    *services.ToolArgumentDecoder
	toolResultWriter       *services.ToolResultWriter
}

func NewDeletePaymentSpendRuleTool(
	deletePaymentSpendRule *use_cases.DeletePaymentSpendRule,
	toolArgumentDecoder *services.ToolArgumentDecoder,
	toolResultWriter *services.ToolResultWriter,
) *DeletePaymentSpendRuleTool {
	return &DeletePaymentSpendRuleTool{
		deletePaymentSpendRule: deletePaymentSpendRule,
		toolArgumentDecoder:    toolArgumentDecoder,
		toolResultWriter:       toolResultWriter,
	}
}

func (t *DeletePaymentSpendRuleTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        DeletePaymentSpendRuleToolName,
		Description: "Delete a spend rule; the agent cannot spend its token until a new rule covers it.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *DeletePaymentSpendRuleTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args DeletePaymentSpendRuleArgs,
) (*mcp.CallToolResult, any, error) {
	id, err := t.toolArgumentDecoder.Uuid("id", args.Id)
	if err != nil {
		return t.toolResultWriter.WriteError(DeletePaymentSpendRuleToolName, err), nil, nil
	}
	err = t.deletePaymentSpendRule.Execute(ctx, &requests.DeletePaymentSpendRuleRequest{Id: id})
	return t.toolResultWriter.Write(DeletePaymentSpendRuleToolName, map[string]bool{"deleted": true}, err), nil, nil
}
