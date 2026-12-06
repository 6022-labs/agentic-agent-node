package configurations

import (
	reasoning_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_job/services"
	"go.uber.org/dig"
)

func AddAgentReasoningJobConfiguration(container *dig.Container) {
	if err := container.Provide(
		services.NewA2ATaskResolver,
		dig.As(new(reasoning_interfaces.A2ATaskResolverInterface)),
	); err != nil {
		panic(err)
	}
}
