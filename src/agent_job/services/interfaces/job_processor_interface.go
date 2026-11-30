package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
)

// JobProcessorInterface runs a claimed job with its kind's handler and stores the outcome.
type JobProcessorInterface interface {
	Kinds() []enums.JobKind
	// ProcessJob decides from ctx's cause whether a stopped job is requeued or canceled; an error means the outcome
	// was not stored, so the job reruns once its lease expires.
	ProcessJob(ctx context.Context, job *models.Job) error
}
