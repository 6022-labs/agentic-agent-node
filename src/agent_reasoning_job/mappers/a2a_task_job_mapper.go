package mappers

import (
	"encoding/json"
	"fmt"

	job_enums "github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	job_requests "github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/requests"
	job_responses "github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/samber/lo"
)

// A2ATaskJobMapper keeps an A2A task as an a2a_task job, its input and result as the job's JSON.
type A2ATaskJobMapper struct{}

func (m A2ATaskJobMapper) ToA2ATask(job *job_responses.JobResponse) (*interfaces.A2ATask, error) {
	task := &interfaces.A2ATask{
		Id:             job.Id,
		OwnerId:        lo.FromPtr(job.OwnerId),
		ConversationId: lo.FromPtr(job.ConversationId),
		// Both follow A2A's task states.
		State:      interfaces.A2ATaskState(job.State),
		Error:      job.Error,
		FinishedAt: job.FinishedAt,
		UpdatedAt:  job.UpdatedAt,
	}
	if err := json.Unmarshal([]byte(job.Input), &task.Input); err != nil {
		return nil, fmt.Errorf("read job %s input: %w", job.Id, err)
	}
	if job.Result != nil {
		task.Result = &interfaces.A2ATaskResult{}
		if err := json.Unmarshal([]byte(*job.Result), task.Result); err != nil {
			return nil, fmt.Errorf("read job %s result: %w", job.Id, err)
		}
	}
	return task, nil
}

func (m A2ATaskJobMapper) ToCreateJobRequest(task *interfaces.A2ATask) (*job_requests.CreateJobRequest, error) {
	input, err := json.Marshal(task.Input)
	if err != nil {
		return nil, fmt.Errorf("write task %s input: %w", task.Id, err)
	}
	return &job_requests.CreateJobRequest{
		Id:             task.Id,
		Kind:           job_enums.JobKindA2ATask,
		Input:          string(input),
		OwnerId:        lo.EmptyableToPtr(task.OwnerId),
		ConversationId: lo.EmptyableToPtr(task.ConversationId),
	}, nil
}

func (m A2ATaskJobMapper) ToGetJobRequest(id string, ownerId string) *job_requests.GetJobRequest {
	return &job_requests.GetJobRequest{Id: id, Kind: job_enums.JobKindA2ATask, OwnerId: ownerId}
}

func (m A2ATaskJobMapper) ToCancelJobRequest(id string, ownerId string) *job_requests.CancelJobRequest {
	return &job_requests.CancelJobRequest{Id: id, Kind: job_enums.JobKindA2ATask, OwnerId: ownerId}
}

func (m A2ATaskJobMapper) ToListJobsRequest(filter *interfaces.A2ATaskFilter) *job_requests.ListJobsRequest {
	request := &job_requests.ListJobsRequest{
		Kind:           job_enums.JobKindA2ATask,
		OwnerId:        filter.OwnerId,
		ConversationId: filter.ConversationId,
		UpdatedAfter:   filter.UpdatedAfter,
		Offset:         filter.Offset,
		Limit:          filter.Limit,
	}
	if filter.State != nil {
		request.State = lo.ToPtr(job_enums.JobState(*filter.State))
	}
	return request
}
