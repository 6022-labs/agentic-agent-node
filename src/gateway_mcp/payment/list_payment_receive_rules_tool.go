package payment

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const ListPaymentReceiveRulesToolName = "list_payment_receive_rules"

type ListPaymentReceiveRulesArgs struct{}

type ListPaymentReceiveRulesTool struct {
	listPaymentReceiveRules *use_cases.ListPaymentReceiveRules
	toolResultWriter        *services.ToolResultWriter
}

func NewListPaymentReceiveRulesTool(
	listPaymentReceiveRules *use_cases.ListPaymentReceiveRules,
	toolResultWriter *services.ToolResultWriter,
) *ListPaymentReceiveRulesTool {
	return &ListPaymentReceiveRulesTool{
		listPaymentReceiveRules: listPaymentReceiveRules,
		toolResultWriter:        toolResultWriter,
	}
}

func (t *ListPaymentReceiveRulesTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: ListPaymentReceiveRulesToolName,
		Description: "List the pricing rules for callers: one per token, each with its prices and who pays " +
			"them.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *ListPaymentReceiveRulesTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ ListPaymentReceiveRulesArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.listPaymentReceiveRules.Execute(ctx)
	return t.toolResultWriter.Write(ListPaymentReceiveRulesToolName, response, err), nil, nil
}
