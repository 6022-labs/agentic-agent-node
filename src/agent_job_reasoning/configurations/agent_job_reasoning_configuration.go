package configurations

import (
	"github.com/6022-labs/agentic-agent-node/src/agent_job/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_job_reasoning/services"
	"go.uber.org/dig"
)

func AddAgentJobReasoningConfiguration(container *dig.Container) {
	if err := container.Provide(
		services.NewA2ATaskJobHandler,
		dig.Group("job_handlers"),
		dig.As(new(interfaces.JobHandlerInterface)),
	); err != nil {
		panic(err)
	}
}
