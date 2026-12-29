package configurations

import (
	mvc_interfaces "github.com/6022-labs/agentic-agent-node/src/common/mvc/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/access"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/controllers"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/core"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/identity"
	mcp_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway_mcp/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/knowledge"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/payment"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/reasoning"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"go.uber.org/dig"
)

// AddGatewayMcpConfiguration wires the MCP controller and one tool per gateway use case.
func AddGatewayMcpConfiguration(container *dig.Container) {
	addServicesConfiguration(container)
	addControllersConfiguration(container)
	addAccessConfiguration(container)
	addCoreConfiguration(container)
	addIdentityConfiguration(container)
	addKnowledgeConfiguration(container)
	addPaymentConfiguration(container)
	addReasoningConfiguration(container)
}

func addServicesConfiguration(container *dig.Container) {
	providers := []any{
		services.NewToolResultWriter,
		services.NewToolArgumentDecoder,
	}
	for _, p := range providers {
		if err := container.Provide(p); err != nil {
			panic(err)
		}
	}
}

func addControllersConfiguration(container *dig.Container) {
	if err := container.Provide(
		controllers.NewMcpController,
		dig.Group("gateway_controllers"),
		dig.As(new(mvc_interfaces.AuthAwareControllerInterface)),
	); err != nil {
		panic(err)
	}
}

func addAccessConfiguration(container *dig.Container) {
	provideTool(container, access.NewGetMyAccessTool)
	provideTool(container, access.NewListAccessGrantsTool)
	provideTool(container, access.NewCreateAccessGrantTool)
	provideTool(container, access.NewUpdateAccessGrantTool)
	provideTool(container, access.NewDeleteAccessGrantTool)
}

func addCoreConfiguration(container *dig.Container) {
	provideTool(container, core.NewGetAgent6022Tool)
	provideTool(container, core.NewGetAgentCardTool)
	provideTool(container, core.NewGetConfigTool)
}

func addIdentityConfiguration(container *dig.Container) {
	provideTool(container, identity.NewCheckAgentEnsTool)
	provideTool(container, identity.NewCheckAgentMintTool)
	provideTool(container, identity.NewGetAgentRegistrationTool)
	provideTool(container, identity.NewGetAgentSoulTool)
	provideTool(container, identity.NewListAgentCollectionsTool)
	provideTool(container, identity.NewSaveAgentRegistrationTool)
	provideTool(container, identity.NewSelfRegisterAgentTool)
}

func addKnowledgeConfiguration(container *dig.Container) {
	provideTool(container, knowledge.NewAppendConversationMessagesTool)
	provideTool(container, knowledge.NewCreateConversationTool)
	provideTool(container, knowledge.NewListConversationMessagesTool)
	provideTool(container, knowledge.NewListConversationsTool)
	provideTool(container, knowledge.NewUpdateConversationTool)
}

func addPaymentConfiguration(container *dig.Container) {
	provideTool(container, payment.NewCreatePaymentReceiveRuleTool)
	provideTool(container, payment.NewCreatePaymentSpendRuleTool)
	provideTool(container, payment.NewDeletePaymentReceivePolicyTool)
	provideTool(container, payment.NewDeletePaymentReceiveRuleTool)
	provideTool(container, payment.NewDeletePaymentSpendPolicyTool)
	provideTool(container, payment.NewDeletePaymentSpendRuleTool)
	provideTool(container, payment.NewGetPaymentReceivePolicyTool)
	provideTool(container, payment.NewGetPaymentSpendPolicyTool)
	provideTool(container, payment.NewGetPaymentTokenTool)
	provideTool(container, payment.NewListPaymentReceiveRulesTool)
	provideTool(container, payment.NewListPaymentSpendRulesTool)
	provideTool(container, payment.NewUpdatePaymentReceiveRuleTool)
	provideTool(container, payment.NewUpdatePaymentSpendPolicyTool)
	provideTool(container, payment.NewUpdatePaymentSpendRuleTool)
}

func addReasoningConfiguration(container *dig.Container) {
	provideTool(container, reasoning.NewCreateMcpConnectionTool)
	provideTool(container, reasoning.NewDeleteLlmConfigTool)
	provideTool(container, reasoning.NewDeleteMcpConnectionTool)
	provideTool(container, reasoning.NewDiscoverMcpServerToolsTool)
	provideTool(container, reasoning.NewGetAgentGuidanceTool)
	provideTool(container, reasoning.NewGetLlmConfigTool)
	provideTool(container, reasoning.NewListMcpConnectionsTool)
	provideTool(container, reasoning.NewListSelfToolsTool)
	provideTool(container, reasoning.NewSetAgentGuidanceTool)
	provideTool(container, reasoning.NewSetLlmConfigTool)
	provideTool(container, reasoning.NewUpdateMcpConnectionTool)
	provideTool(container, reasoning.NewUpdateSelfToolTool)
}

func provideTool(container *dig.Container, ctor any) {
	if err := container.Provide(
		ctor,
		dig.Group("gateway_mcp_tools"),
		dig.As(new(mcp_interfaces.ToolInterface)),
	); err != nil {
		panic(err)
	}
}
