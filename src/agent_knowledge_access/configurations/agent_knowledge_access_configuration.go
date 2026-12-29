package configurations

import (
	knowledge_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_knowledge/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_knowledge_access/services"
	"go.uber.org/dig"
)

func AddAgentKnowledgeAccessConfiguration(container *dig.Container) {
	if err := container.Provide(
		services.NewMemoryAccessChecker,
		dig.As(new(knowledge_interfaces.MemoryAccessCheckerInterface)),
	); err != nil {
		panic(err)
	}
}
