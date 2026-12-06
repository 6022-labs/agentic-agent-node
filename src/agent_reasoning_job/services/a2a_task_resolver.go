package services

import (
	"context"

	job_use_cases "github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_job/mappers"
)

// A2ATaskResolver keeps A2A tasks as a2a_task jobs.
type A2ATaskResolver struct {
	createJob job_use_cases.CreateJobInterface
	getJob    job_use_cases.GetJobInterface
	listJobs  job_use_cases.ListJobsInterface
	cancelJob job_use_cases.CancelJobInterface
	mapper    mappers.A2ATaskJobMapper
}

func NewA2ATaskResolver(
	createJob job_use_cases.CreateJobInterface,
	getJob job_use_cases.GetJobInterface,
	listJobs job_use_cases.ListJobsInterface,
	cancelJob job_use_cases.CancelJobInterface,
) *A2ATaskResolver {
	return &A2ATaskResolver{createJob: createJob, getJob: getJob, listJobs: listJobs, cancelJob: cancelJob}
}

func (r *A2ATaskResolver) CreateOnce(ctx context.Context, task *interfaces.A2ATask) (*interfaces.A2ATask, bool, error) {
	request, err := r.mapper.ToCreateJobRequest(task)
	if err != nil {
		return nil, false, err
	}
	response, err := r.createJob.Execute(ctx, request)
	if err != nil {
		return nil, false, err
	}
	stored, err := r.mapper.ToA2ATask(&response.Job)
	return stored, response.Created, err
}

func (r *A2ATaskResolver) Get(ctx context.Context, id string, ownerId string) (*interfaces.A2ATask, error) {
	response, err := r.getJob.Execute(ctx, r.mapper.ToGetJobRequest(id, ownerId))
	if err != nil || response.Job == nil {
		return nil, err
	}
	return r.mapper.ToA2ATask(response.Job)
}

func (r *A2ATaskResolver) List(
	ctx context.Context,
	filter *interfaces.A2ATaskFilter,
) ([]interfaces.A2ATask, int64, error) {
	response, err := r.listJobs.Execute(ctx, r.mapper.ToListJobsRequest(filter))
	if err != nil {
		return nil, 0, err
	}
	tasks := make([]interfaces.A2ATask, 0, len(response.Jobs))
	for i := range response.Jobs {
		task, err := r.mapper.ToA2ATask(&response.Jobs[i])
		if err != nil {
			return nil, 0, err
		}
		tasks = append(tasks, *task)
	}
	return tasks, response.Total, nil
}

func (r *A2ATaskResolver) RequestCancel(ctx context.Context, id string, ownerId string) (bool, error) {
	response, err := r.cancelJob.Execute(ctx, r.mapper.ToCancelJobRequest(id, ownerId))
	if err != nil {
		return false, err
	}
	return response.Canceled, nil
}
