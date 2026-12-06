package responses

import (
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
)

// JobResponse's Input and Result are the kind handler's own JSON.
type JobResponse struct {
	Id             string
	Kind           enums.JobKind
	State          enums.JobState
	Input          string
	Result         *string
	Error          *string
	OwnerId        *string
	ConversationId *string
	FinishedAt     *time.Time
	UpdatedAt      time.Time
}

func (r *JobResponse) FromJob(job *models.Job) {
	r.Id = job.Id
	r.Kind = job.Kind
	r.State = job.State
	r.Input = job.Input
	r.Result = job.Result
	r.Error = job.Error
	r.OwnerId = job.OwnerId
	r.ConversationId = job.ConversationId
	r.FinishedAt = job.FinishedAt
	r.UpdatedAt = job.UpdatedAt
}
