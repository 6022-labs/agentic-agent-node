package services_test

import (
	"context"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/settings"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
)

const testJobKind enums.JobKind = "test"

const timedLease = time.Second

func newJobProcessingSettings() *settings.JobProcessingSettings {
	return &settings.JobProcessingSettings{
		TickInterval:      time.Second,
		LeaseDuration:     time.Minute,
		MaxConcurrentJobs: 4,
		MaxAttempts:       3,
		Retention:         time.Hour,
		PurgeInterval:     time.Hour,
	}
}

func newClaimedJob(id string) *models.Job {
	return model_builders.NewJobBuilder().
		WithId(id).
		WithKind(testJobKind).
		WithState(enums.JobStateWorking).
		WithAttempts(1).
		WithLeaseId("lease-" + id).
		Build()
}

func anyJob(*models.Job) bool { return true }

func liveCtx(ctx context.Context) bool { return ctx.Err() == nil }
