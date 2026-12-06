package responses

import "github.com/6022-labs/agentic-agent-node/src/agent_job/models"

type ListJobsResponse struct {
	Jobs  []JobResponse
	Total int64
}

func (r *ListJobsResponse) FromJobs(jobs []models.Job, total int64) {
	r.Jobs = make([]JobResponse, len(jobs))
	for i := range jobs {
		r.Jobs[i].FromJob(&jobs[i])
	}
	r.Total = total
}
