package services

import (
	"context"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/settings"
)

type FinishedJobPurger struct {
	jobRepository         repositories.JobRepositoryInterface
	jobProcessingSettings *settings.JobProcessingSettings
}

func NewFinishedJobPurger(
	jobRepository repositories.JobRepositoryInterface,
	jobProcessingSettings *settings.JobProcessingSettings,
) *FinishedJobPurger {
	return &FinishedJobPurger{
		jobRepository:         jobRepository,
		jobProcessingSettings: jobProcessingSettings,
	}
}

func (p *FinishedJobPurger) PurgeFinishedJobs(ctx context.Context) error {
	return p.jobRepository.DeleteFinishedBefore(ctx, time.Now().Add(-p.jobProcessingSettings.Retention))
}
