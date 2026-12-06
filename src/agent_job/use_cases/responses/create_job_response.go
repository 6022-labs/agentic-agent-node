package responses

import "github.com/6022-labs/agentic-agent-node/src/agent_job/models"

type CreateJobResponse struct {
	Job     JobResponse
	Created bool
}

func (r *CreateJobResponse) FromJob(job *models.Job, created bool) {
	r.Job.FromJob(job)
	r.Created = created
}
