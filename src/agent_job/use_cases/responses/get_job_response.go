package responses

import "github.com/6022-labs/agentic-agent-node/src/agent_job/models"

// GetJobResponse's Job is nil when there is none.
type GetJobResponse struct {
	Job *JobResponse
}

func (r *GetJobResponse) FromJob(job *models.Job) {
	if job == nil {
		return
	}
	r.Job = &JobResponse{}
	r.Job.FromJob(job)
}
