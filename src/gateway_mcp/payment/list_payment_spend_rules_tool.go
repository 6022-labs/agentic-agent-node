package payment

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const ListPaymentSpendRulesToolName = "list_payment_spend_rules"

type ListPaymentSpendRulesArgs struct{}

type ListPaymentSpendRulesTool struct {
	listPaymentSpendRules *use_cases.ListPaymentSpendRules
	toolResultWriter      *services.ToolResultWriter
}

func NewListPaymentSpendRulesTool(
	listPaymentSpendRules *use_cases.ListPaymentSpendRules,
	toolResultWriter *services.ToolResultWriter,
) *ListPaymentSpendRulesTool {
	return &ListPaymentSpendRulesTool{
		listPaymentSpendRules: listPaymentSpendRules,
		toolResultWriter:      toolResultWriter,
	}
}

func (t *ListPaymentSpendRulesTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        ListPaymentSpendRulesToolName,
		Description: "List the agent's spend rules, one per token, with what each budget spent this period.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *ListPaymentSpendRulesTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ ListPaymentSpendRulesArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.listPaymentSpendRules.Execute(ctx)
	return t.toolResultWriter.Write(ListPaymentSpendRulesToolName, response, err), nil, nil
}
