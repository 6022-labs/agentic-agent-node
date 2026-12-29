package configurations

import (
	"github.com/6022-labs/agentic-agent-node/src/agent_access_mvc"
	mvc_interfaces "github.com/6022-labs/agentic-agent-node/src/common/mvc/interfaces"
	"go.uber.org/dig"
)

func AddAgentAccessMvcConfiguration(container *dig.Container) {
	provideController(container, agent_access_mvc.NewCallerAccessController)
	provideController(container, agent_access_mvc.NewAccessGrantsController)
}

func provideController(container *dig.Container, ctor any) {
	if err := container.Provide(
		ctor,
		dig.Group("runtime_controllers"),
		dig.As(new(mvc_interfaces.ControllerInterface)),
	); err != nil {
		panic(err)
	}
}
