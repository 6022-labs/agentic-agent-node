package payment

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const CreatePaymentSpendRuleToolName = "create_payment_spend_rule"

type CreatePaymentSpendRuleArgs struct {
	PaymentSpendRuleArgs
}

type CreatePaymentSpendRuleTool struct {
	createPaymentSpendRule *use_cases.CreatePaymentSpendRule
	toolResultWriter       *services.ToolResultWriter
}

func NewCreatePaymentSpendRuleTool(
	createPaymentSpendRule *use_cases.CreatePaymentSpendRule,
	toolResultWriter *services.ToolResultWriter,
) *CreatePaymentSpendRuleTool {
	return &CreatePaymentSpendRuleTool{
		createPaymentSpendRule: createPaymentSpendRule,
		toolResultWriter:       toolResultWriter,
	}
}

func (t *CreatePaymentSpendRuleTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: CreatePaymentSpendRuleToolName,
		Description: "Create the spend rule of one token. The agent pays a quote only if its payee is allowed by " +
			"update_payment_spend_policy (nobody by default), its token has a rule, and the amount fits " +
			"the cap and every window. Needs a minted agent.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(false)},
	}, t.handle)
}

func (t *CreatePaymentSpendRuleTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args CreatePaymentSpendRuleArgs,
) (*mcp.CallToolResult, any, error) {
	request, err := args.Request()
	if err != nil {
		return t.toolResultWriter.WriteError(CreatePaymentSpendRuleToolName, err), nil, nil
	}
	response, err := t.createPaymentSpendRule.Execute(ctx, request)
	return t.toolResultWriter.Write(CreatePaymentSpendRuleToolName, response, err), nil, nil
}
