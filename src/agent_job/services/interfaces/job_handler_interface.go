package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
)

// JobHandlerInterface runs the jobs of one kind; a replica only claims the kinds it has a handler for.
type JobHandlerInterface interface {
	Kind() enums.JobKind
	// Handle returns the job's result; it must stop soon after ctx ends, and be safe to rerun after a crash.
	Handle(ctx context.Context, job *models.Job) (string, error)
}
