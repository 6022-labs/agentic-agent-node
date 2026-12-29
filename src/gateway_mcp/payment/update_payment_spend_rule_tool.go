package payment

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const UpdatePaymentSpendRuleToolName = "update_payment_spend_rule"

type UpdatePaymentSpendRuleArgs struct {
	Id string `json:"id" jsonschema:"rule id (see list_payment_spend_rules)"`
	PaymentSpendRuleArgs
}

type UpdatePaymentSpendRuleTool struct {
	updatePaymentSpendRule *use_cases.UpdatePaymentSpendRule
	toolArgumentDecoder    *services.ToolArgumentDecoder
	toolResultWriter       *services.ToolResultWriter
}

func NewUpdatePaymentSpendRuleTool(
	updatePaymentSpendRule *use_cases.UpdatePaymentSpendRule,
	toolArgumentDecoder *services.ToolArgumentDecoder,
	toolResultWriter *services.ToolResultWriter,
) *UpdatePaymentSpendRuleTool {
	return &UpdatePaymentSpendRuleTool{
		updatePaymentSpendRule: updatePaymentSpendRule,
		toolArgumentDecoder:    toolArgumentDecoder,
		toolResultWriter:       toolResultWriter,
	}
}

func (t *UpdatePaymentSpendRuleTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: UpdatePaymentSpendRuleToolName,
		Description: "Replace a spend rule. Omitted fields are cleared: resend the cap and every window to keep them. A " +
			"window keeps its spend only if its windowSeconds and the token stay.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *UpdatePaymentSpendRuleTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args UpdatePaymentSpendRuleArgs,
) (*mcp.CallToolResult, any, error) {
	id, err := t.toolArgumentDecoder.Uuid("id", args.Id)
	if err != nil {
		return t.toolResultWriter.WriteError(UpdatePaymentSpendRuleToolName, err), nil, nil
	}
	request, err := args.Request()
	if err != nil {
		return t.toolResultWriter.WriteError(UpdatePaymentSpendRuleToolName, err), nil, nil
	}
	response, err := t.updatePaymentSpendRule.Execute(ctx, &requests.UpdatePaymentSpendRuleRequest{
		Id:                          id,
		SavePaymentSpendRuleRequest: *request,
	})
	return t.toolResultWriter.Write(UpdatePaymentSpendRuleToolName, response, err), nil, nil
}
