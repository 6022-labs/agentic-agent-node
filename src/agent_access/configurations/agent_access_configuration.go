package configurations

import (
	"github.com/6022-labs/agentic-agent-node/src/agent_access/metrics"
	metrics_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_access/metrics/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/services"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases"
	"go.uber.org/dig"
)

func AddAgentAccessConfiguration(container *dig.Container) {
	if err := container.Provide(
		metrics.NewAccessMetrics,
		dig.As(new(metrics_interfaces.AccessMetricsInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		services.NewApiKeyGenerator,
		dig.As(new(interfaces.ApiKeyGeneratorInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		use_cases.NewSyncSystemGrant,
		dig.As(new(use_cases.SyncSystemGrantInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		use_cases.NewCheckCallerPermission,
		dig.As(new(use_cases.CheckCallerPermissionInterface)),
	); err != nil {
		panic(err)
	}

	useCaseProviders := []any{
		use_cases.NewGetCallerAccess,
		use_cases.NewListAccessGrants,
		use_cases.NewCreateAccessGrant,
		use_cases.NewUpdateAccessGrant,
		use_cases.NewDeleteAccessGrant,
	}
	for _, p := range useCaseProviders {
		if err := container.Provide(p); err != nil {
			panic(err)
		}
	}
}
