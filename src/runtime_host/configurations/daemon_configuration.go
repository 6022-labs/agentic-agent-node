package configurations

import (
	"context"

	job_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_job/services/interfaces"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/dig"
)

// ConfigureDaemon starts the background daemons and stops them before Fiber shuts down.
func ConfigureDaemon(container *dig.Container) {
	err := container.Invoke(func(
		app *fiber.App,
		jobProcessorDaemon job_interfaces.JobProcessorDaemonInterface,
		finishedJobPurgeDaemon job_interfaces.FinishedJobPurgeDaemonInterface,
	) {
		jobProcessorDaemon.Start(context.Background())
		finishedJobPurgeDaemon.Start(context.Background())
		app.Hooks().OnPreShutdown(func() error {
			jobProcessorDaemon.Stop()
			finishedJobPurgeDaemon.Stop()
			return nil
		})
	})
	if err != nil {
		panic(err)
	}
}
