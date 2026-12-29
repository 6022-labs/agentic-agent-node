package configurations

import (
	common_metrics "github.com/6022-labs/agentic-agent-node/src/common/metrics"
	common_metrics_interfaces "github.com/6022-labs/agentic-agent-node/src/common/metrics/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	mvc_interfaces "github.com/6022-labs/agentic-agent-node/src/common/mvc/interfaces"
	mvc_middlewares "github.com/6022-labs/agentic-agent-node/src/common/mvc/middlewares"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mvc/access"
	access_middlewares "github.com/6022-labs/agentic-agent-node/src/gateway_mvc/access/middlewares"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mvc/core"
	core_middlewares "github.com/6022-labs/agentic-agent-node/src/gateway_mvc/core/middlewares"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mvc/identity"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mvc/knowledge"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mvc/metrics"
	metrics_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway_mvc/metrics/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mvc/payment"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mvc/reasoning"
	reasoning_middlewares "github.com/6022-labs/agentic-agent-node/src/gateway_mvc/reasoning/middlewares"
	"go.uber.org/dig"
)

// AddGatewayMvcConfiguration wires the gateway controllers and middlewares by
// delegating to each per-domain sub-configuration.
func AddGatewayMvcConfiguration(container *dig.Container) {
	addAccessConfiguration(container)
	addCoreConfiguration(container)
	addIdentityConfiguration(container)
	addKnowledgeConfiguration(container)
	addPaymentConfiguration(container)
	addReasoningConfiguration(container)
}

func addAccessConfiguration(container *dig.Container) {
	if err := container.Provide(access_middlewares.NewAuthenticationMiddleware); err != nil {
		panic(err)
	}

	provideController(container, access.NewMyAccessController)
	provideController(container, access.NewAccessGrantsController)
}

func addCoreConfiguration(container *dig.Container) {
	if err := container.Provide(core_middlewares.NewAgentTelemetryContextMiddleware); err != nil {
		panic(err)
	}

	if err := container.Provide(func() common_metrics_interfaces.ApiRequestMetricsInterface {
		return common_metrics.NewApiRequestMetrics("agentic_gateway_api")
	}); err != nil {
		panic(err)
	}
	if err := container.Provide(mvc_middlewares.NewApiRequestMetricsMiddleware); err != nil {
		panic(err)
	}
	if err := container.Provide(mvc.NewErrorWriter); err != nil {
		panic(err)
	}

	if err := container.Provide(
		metrics.NewAuthMetrics,
		dig.As(new(metrics_interfaces.AuthMetricsInterface)),
	); err != nil {
		panic(err)
	}

	provideController(container, core.NewHealthController)
	provideController(container, core.NewReadinessController)
	provideController(container, core.NewAuthController)
	provideController(container, core.NewConfigController)
	provideController(container, core.NewWellKnownController)
}

func addIdentityConfiguration(container *dig.Container) {
	provideController(container, identity.NewAgentRegistrationController)
	provideController(container, identity.NewAgentCollectionsController)
	provideController(container, identity.NewAgentSoulController)
}

func addKnowledgeConfiguration(container *dig.Container) {
	provideController(container, knowledge.NewConversationsController)
}

func addPaymentConfiguration(container *dig.Container) {
	provideController(container, payment.NewPaymentReceivePolicyController)
	provideController(container, payment.NewPaymentReceiveRuleController)
	provideController(container, payment.NewPaymentSpendPolicyController)
	provideController(container, payment.NewPaymentSpendRuleController)
	provideController(container, payment.NewPaymentTokenController)
}

func addReasoningConfiguration(container *dig.Container) {
	if err := container.Provide(reasoning_middlewares.NewResponseAccessGateMiddleware); err != nil {
		panic(err)
	}

	provideController(container, reasoning.NewResponseController)
	provideController(container, reasoning.NewLlmConfigController)
	provideController(container, reasoning.NewMcpConfigController)
	provideController(container, reasoning.NewSelfToolConfigController)
	provideController(container, reasoning.NewA2AMessageController)
	provideController(container, reasoning.NewAgentGuidanceController)
}

func provideController(container *dig.Container, ctor any) {
	if err := container.Provide(
		ctor,
		dig.Group("gateway_controllers"),
		dig.As(new(mvc_interfaces.AuthAwareControllerInterface)),
	); err != nil {
		panic(err)
	}
}
