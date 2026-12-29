package configurations

import (
	identity_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity_access/services"
	"go.uber.org/dig"
)

func AddAgentIdentityAccessConfiguration(container *dig.Container) {
	if err := container.Provide(
		services.NewAccessSynchronizer,
		dig.As(new(identity_interfaces.AccessSynchronizerInterface)),
	); err != nil {
		panic(err)
	}
}
