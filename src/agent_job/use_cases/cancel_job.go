package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

type CancelJobInterface interface {
	// Execute cancels or stops the owner's job of that kind; Canceled is false when it is missing or finished.
	Execute(ctx context.Context, request *requests.CancelJobRequest) (*responses.CancelJobResponse, error)
}

type CancelJob struct {
	jobRepository repositories.JobRepositoryInterface
}

func NewCancelJob(jobRepository repositories.JobRepositoryInterface) *CancelJob {
	return &CancelJob{jobRepository: jobRepository}
}

func (u *CancelJob) Execute(
	ctx context.Context,
	request *requests.CancelJobRequest,
) (*responses.CancelJobResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	job, err := u.jobRepository.GetByOwner(ctx, request.Id, request.OwnerId)
	if err != nil {
		return nil, errors.NewInternalError("job_cancel_failed", err)
	}
	if job == nil || job.Kind != request.Kind {
		return &responses.CancelJobResponse{}, nil
	}

	canceled, err := u.jobRepository.RequestCancel(ctx, job.Id)
	if err != nil {
		return nil, errors.NewInternalError("job_cancel_failed", err)
	}
	return &responses.CancelJobResponse{Canceled: canceled}, nil
}
