package payment

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const UpdatePaymentSpendPolicyToolName = "update_payment_spend_policy"

type UpdatePaymentSpendPolicyArgs struct {
	PayToPatterns []string `json:"payToPatterns" jsonschema:"payee addresses, or regexes written in lowercase ('.*' allows every payee)"`
}

type UpdatePaymentSpendPolicyTool struct {
	updatePaymentSpendPolicy *use_cases.UpdatePaymentSpendPolicy
	toolResultWriter         *services.ToolResultWriter
}

func NewUpdatePaymentSpendPolicyTool(
	updatePaymentSpendPolicy *use_cases.UpdatePaymentSpendPolicy,
	toolResultWriter *services.ToolResultWriter,
) *UpdatePaymentSpendPolicyTool {
	return &UpdatePaymentSpendPolicyTool{
		updatePaymentSpendPolicy: updatePaymentSpendPolicy,
		toolResultWriter:         toolResultWriter,
	}
}

func (t *UpdatePaymentSpendPolicyTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: UpdatePaymentSpendPolicyToolName,
		Description: "Replace the list of payees the agent may pay, whatever the token; an empty list pays " +
			"nobody.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *UpdatePaymentSpendPolicyTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args UpdatePaymentSpendPolicyArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.updatePaymentSpendPolicy.Execute(
		ctx,
		&requests.UpdatePaymentSpendPolicyRequest{PayToPatterns: args.PayToPatterns},
	)
	return t.toolResultWriter.Write(UpdatePaymentSpendPolicyToolName, response, err), nil, nil
}
