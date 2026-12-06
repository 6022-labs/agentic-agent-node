package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

type ListJobsInterface interface {
	// Execute pages the owner's jobs of a kind, most recently updated first, with their total.
	Execute(ctx context.Context, request *requests.ListJobsRequest) (*responses.ListJobsResponse, error)
}

type ListJobs struct {
	jobRepository repositories.JobRepositoryInterface
}

func NewListJobs(jobRepository repositories.JobRepositoryInterface) *ListJobs {
	return &ListJobs{jobRepository: jobRepository}
}

func (u *ListJobs) Execute(
	ctx context.Context,
	request *requests.ListJobsRequest,
) (*responses.ListJobsResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	filter := request.ToJobOwnerFilter()
	total, err := u.jobRepository.CountByOwner(ctx, filter)
	if err != nil {
		return nil, errors.NewInternalError("job_list_failed", err)
	}
	jobs, err := u.jobRepository.ListByOwner(ctx, filter, request.Offset, request.Limit)
	if err != nil {
		return nil, errors.NewInternalError("job_list_failed", err)
	}
	response := &responses.ListJobsResponse{}
	response.FromJobs(jobs, total)
	return response, nil
}
