package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

type GetJobInterface interface {
	// Execute returns the owner's job of that kind; Job is nil when there is none.
	Execute(ctx context.Context, request *requests.GetJobRequest) (*responses.GetJobResponse, error)
}

type GetJob struct {
	jobRepository repositories.JobRepositoryInterface
}

func NewGetJob(jobRepository repositories.JobRepositoryInterface) *GetJob {
	return &GetJob{jobRepository: jobRepository}
}

func (u *GetJob) Execute(ctx context.Context, request *requests.GetJobRequest) (*responses.GetJobResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	job, err := u.jobRepository.GetByOwner(ctx, request.Id, request.OwnerId)
	if err != nil {
		return nil, errors.NewInternalError("job_lookup_failed", err)
	}
	if job != nil && job.Kind != request.Kind {
		job = nil
	}
	response := &responses.GetJobResponse{}
	response.FromJob(job)
	return response, nil
}
