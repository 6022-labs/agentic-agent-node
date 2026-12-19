package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/samber/lo"
)

type CreateJobInterface interface {
	// Execute creates the job once per Id: a retry gets it back, Created false; another owner's or kind's Id conflicts.
	Execute(ctx context.Context, request *requests.CreateJobRequest) (*responses.CreateJobResponse, error)
}

type CreateJob struct {
	jobRepository repositories.JobRepositoryInterface
	jobAnnouncer  interfaces.JobAnnouncerInterface
}

func NewCreateJob(
	jobRepository repositories.JobRepositoryInterface,
	jobAnnouncer interfaces.JobAnnouncerInterface,
) *CreateJob {
	return &CreateJob{jobRepository: jobRepository, jobAnnouncer: jobAnnouncer}
}

func (u *CreateJob) Execute(
	ctx context.Context,
	request *requests.CreateJobRequest,
) (*responses.CreateJobResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	job, created, err := u.jobRepository.CreateOnce(ctx, request.ToJob())
	if err != nil {
		return nil, errors.NewInternalError("job_create_failed", err)
	}
	if !created && (job.Kind != request.Kind || lo.FromPtr(job.OwnerId) != lo.FromPtr(request.OwnerId)) {
		return nil, errors.NewConflictError("job_id_taken", "a job already uses that id")
	}
	if created {
		u.jobAnnouncer.Announce()
	}
	response := &responses.CreateJobResponse{}
	response.FromJob(job, created)
	return response, nil
}
