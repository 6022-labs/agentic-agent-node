package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
)

const (
	DaemonTickOutcomeIdle      = "idle"
	DaemonTickOutcomeProcessed = "processed"
	DaemonTickOutcomeSaturated = "saturated"
	DaemonTickOutcomeFailed    = "failed"
)

const (
	JobOutcomeCompleted = "completed"
	JobOutcomeFailed    = "failed"
	JobOutcomeCanceled  = "canceled"
	JobOutcomeRequeued  = "requeued"
	JobOutcomeAbandoned = "abandoned"
	JobOutcomeLeaseLost = "lease_lost"
	// JobOutcomeNotRecorded: the database refused the outcome, so the job reruns.
	JobOutcomeNotRecorded = "not_recorded"
)

// JobMetricsInterface records the processor daemon's ticks and how each job it ran ended.
type JobMetricsInterface interface {
	RecordDaemonTick(ctx context.Context, outcome string)
	RecordJobFinished(ctx context.Context, kind enums.JobKind, outcome string)
}
