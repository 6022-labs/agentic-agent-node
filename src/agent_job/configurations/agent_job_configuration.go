package configurations

import (
	"github.com/6022-labs/agentic-agent-node/src/agent_job/metrics"
	metrics_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_job/metrics/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/services"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/settings"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases"
	"go.uber.org/dig"
)

func AddAgentJobConfiguration(container *dig.Container) {
	if err := container.Provide(settings.NewJobProcessingSettings); err != nil {
		panic(err)
	}

	if err := container.Provide(
		metrics.NewJobMetrics,
		dig.As(new(metrics_interfaces.JobMetricsInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		services.NewJobAnnouncer,
		dig.As(new(interfaces.JobAnnouncerInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		services.NewJobProcessor,
		dig.As(new(interfaces.JobProcessorInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		services.NewFinishedJobPurger,
		dig.As(new(interfaces.FinishedJobPurgerInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		services.NewFinishedJobPurgeDaemon,
		dig.As(new(interfaces.FinishedJobPurgeDaemonInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		services.NewJobProcessorDaemon,
		dig.As(new(interfaces.JobProcessorDaemonInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		use_cases.NewCreateJob,
		dig.As(new(use_cases.CreateJobInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		use_cases.NewGetJob,
		dig.As(new(use_cases.GetJobInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		use_cases.NewListJobs,
		dig.As(new(use_cases.ListJobsInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		use_cases.NewCancelJob,
		dig.As(new(use_cases.CancelJobInterface)),
	); err != nil {
		panic(err)
	}
}
