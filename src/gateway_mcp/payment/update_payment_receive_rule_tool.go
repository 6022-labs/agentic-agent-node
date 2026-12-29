package payment

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const UpdatePaymentReceiveRuleToolName = "update_payment_receive_rule"

type UpdatePaymentReceiveRuleArgs struct {
	Id string `json:"id" jsonschema:"rule id (see list_payment_receive_rules)"`
	PaymentReceiveRuleArgs
}

type UpdatePaymentReceiveRuleTool struct {
	updatePaymentReceiveRule *use_cases.UpdatePaymentReceiveRule
	toolArgumentDecoder      *services.ToolArgumentDecoder
	toolResultWriter         *services.ToolResultWriter
}

func NewUpdatePaymentReceiveRuleTool(
	updatePaymentReceiveRule *use_cases.UpdatePaymentReceiveRule,
	toolArgumentDecoder *services.ToolArgumentDecoder,
	toolResultWriter *services.ToolResultWriter,
) *UpdatePaymentReceiveRuleTool {
	return &UpdatePaymentReceiveRuleTool{
		updatePaymentReceiveRule: updatePaymentReceiveRule,
		toolArgumentDecoder:      toolArgumentDecoder,
		toolResultWriter:         toolResultWriter,
	}
}

func (t *UpdatePaymentReceiveRuleTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: UpdatePaymentReceiveRuleToolName,
		Description: "Replace a pricing rule: its name, token and every price. Resend the prices to keep: dropping " +
			"the 0 price that lists the owner removes the owner's free access.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *UpdatePaymentReceiveRuleTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args UpdatePaymentReceiveRuleArgs,
) (*mcp.CallToolResult, any, error) {
	id, err := t.toolArgumentDecoder.Uuid("id", args.Id)
	if err != nil {
		return t.toolResultWriter.WriteError(UpdatePaymentReceiveRuleToolName, err), nil, nil
	}
	request, err := args.Request()
	if err != nil {
		return t.toolResultWriter.WriteError(UpdatePaymentReceiveRuleToolName, err), nil, nil
	}
	response, err := t.updatePaymentReceiveRule.Execute(ctx, &requests.UpdatePaymentReceiveRuleRequest{
		Id:                            id,
		SavePaymentReceiveRuleRequest: *request,
	})
	return t.toolResultWriter.Write(UpdatePaymentReceiveRuleToolName, response, err), nil, nil
}
