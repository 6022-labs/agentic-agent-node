package payment

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const CreatePaymentReceiveRuleToolName = "create_payment_receive_rule"

type CreatePaymentReceiveRuleArgs struct {
	PaymentReceiveRuleArgs
}

type CreatePaymentReceiveRuleTool struct {
	createPaymentReceiveRule *use_cases.CreatePaymentReceiveRule
	toolResultWriter         *services.ToolResultWriter
}

func NewCreatePaymentReceiveRuleTool(
	createPaymentReceiveRule *use_cases.CreatePaymentReceiveRule,
	toolResultWriter *services.ToolResultWriter,
) *CreatePaymentReceiveRuleTool {
	return &CreatePaymentReceiveRuleTool{
		createPaymentReceiveRule: createPaymentReceiveRule,
		toolResultWriter:         toolResultWriter,
	}
}

func (t *CreatePaymentReceiveRuleTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: CreatePaymentReceiveRuleToolName,
		Description: "Create the pricing rule of one token, holding every price of that token: charging everyone " +
			"but one wallet is two prices, '.*' and that wallet at 0. A token that already has a rule " +
			"($6022 has one by default) needs update_payment_receive_rule. Needs a minted agent.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(false)},
	}, t.handle)
}

func (t *CreatePaymentReceiveRuleTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args CreatePaymentReceiveRuleArgs,
) (*mcp.CallToolResult, any, error) {
	request, err := args.Request()
	if err != nil {
		return t.toolResultWriter.WriteError(CreatePaymentReceiveRuleToolName, err), nil, nil
	}
	response, err := t.createPaymentReceiveRule.Execute(ctx, request)
	return t.toolResultWriter.Write(CreatePaymentReceiveRuleToolName, response, err), nil, nil
}
