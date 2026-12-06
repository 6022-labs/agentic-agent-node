package mappers_test

import (
	"encoding/json"
	"testing"
	"time"

	job_enums "github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	job_requests "github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/requests"
	job_responses "github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/responses"
	payment_enums "github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_job/mappers"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

const a2aTaskJobInput = `{"instructions":"be brief","model":"model-1","inputs":[{"role":"user","content":"hello"}],` +
	`"payment":{"method":"x402","payload":{"x402Version":2},"requirements":{"network":"eip155:8453"}}}`

func TestWhenMappingAnA2ATaskJob(t *testing.T) {
	t.Parallel()

	mapper := mappers.A2ATaskJobMapper{}
	input := interfaces.A2ATaskInput{
		Instructions: "be brief",
		Model:        "model-1",
		Inputs:       []interfaces.A2ATaskMessage{{Role: "user", Content: "hello"}},
		Payment: &interfaces.A2ATaskPayment{
			Method:       payment_enums.PaymentMethodX402,
			Payload:      json.RawMessage(`{"x402Version":2}`),
			Requirements: json.RawMessage(`{"network":"eip155:8453"}`),
		},
	}

	t.Run("Given a new A2A task", func(t *testing.T) {
		t.Parallel()

		task := &interfaces.A2ATask{Id: "job-1", OwnerId: "caller-1", ConversationId: "ctx-1", Input: input}

		t.Run("Should ask for an a2a_task job with the owner, conversation and input as JSON", func(t *testing.T) {
			t.Parallel()

			request, err := mapper.ToCreateJobRequest(task)

			assert.NoError(t, err)
			if assert.NotNil(t, request) {
				assert.Equal(t, "job-1", request.Id)
				assert.Equal(t, job_enums.JobKindA2ATask, request.Kind)
				assert.Equal(t, lo.ToPtr("caller-1"), request.OwnerId)
				assert.Equal(t, lo.ToPtr("ctx-1"), request.ConversationId)
				assert.JSONEq(t, a2aTaskJobInput, request.Input)
			}
		})
	})

	t.Run("Given a finished a2a_task job", func(t *testing.T) {
		t.Parallel()

		finishedAt := time.Date(2026, 12, 5, 10, 30, 0, 0, time.UTC)
		job := &job_responses.JobResponse{
			Id:             "job-1",
			Kind:           job_enums.JobKindA2ATask,
			State:          job_enums.JobStateCompleted,
			Input:          a2aTaskJobInput,
			Result:         lo.ToPtr(`{"completed":true,"reply":"answer","paymentReceipt":{"transaction":"0xabc"}}`),
			Error:          lo.ToPtr("none"),
			OwnerId:        lo.ToPtr("caller-1"),
			ConversationId: lo.ToPtr("ctx-1"),
			FinishedAt:     &finishedAt,
			UpdatedAt:      finishedAt,
		}

		t.Run("Should read it as the A2A task with its input and result", func(t *testing.T) {
			t.Parallel()

			task, err := mapper.ToA2ATask(job)

			assert.NoError(t, err)
			assert.Equal(t, &interfaces.A2ATask{
				Id:             "job-1",
				OwnerId:        "caller-1",
				ConversationId: "ctx-1",
				State:          interfaces.A2ATaskStateCompleted,
				Input:          input,
				Result: &interfaces.A2ATaskResult{
					Completed:      true,
					Reply:          "answer",
					PaymentReceipt: json.RawMessage(`{"transaction":"0xabc"}`),
				},
				Error:      lo.ToPtr("none"),
				FinishedAt: &finishedAt,
				UpdatedAt:  finishedAt,
			}, task)
		})
	})

	t.Run("Given a job whose input is not JSON", func(t *testing.T) {
		t.Parallel()

		job := &job_responses.JobResponse{Id: "job-1", Input: "not json"}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			_, err := mapper.ToA2ATask(job)

			assert.ErrorContains(t, err, "read job job-1 input")
		})
	})

	t.Run("Given a job whose result is not JSON", func(t *testing.T) {
		t.Parallel()

		job := &job_responses.JobResponse{Id: "job-1", Input: a2aTaskJobInput, Result: lo.ToPtr("not json")}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			_, err := mapper.ToA2ATask(job)

			assert.ErrorContains(t, err, "read job job-1 result")
		})
	})

	t.Run("Given a get by id and owner", func(t *testing.T) {
		t.Parallel()

		t.Run("Should ask for that owner's a2a_task job", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t,
				&job_requests.GetJobRequest{Id: "job-1", Kind: job_enums.JobKindA2ATask, OwnerId: "caller-1"},
				mapper.ToGetJobRequest("job-1", "caller-1"),
			)
		})
	})

	t.Run("Given a cancel by id and owner", func(t *testing.T) {
		t.Parallel()

		t.Run("Should cancel only that owner's a2a_task job", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t,
				&job_requests.CancelJobRequest{Id: "job-1", Kind: job_enums.JobKindA2ATask, OwnerId: "caller-1"},
				mapper.ToCancelJobRequest("job-1", "caller-1"),
			)
		})
	})

	t.Run("Given a filter on a conversation, a state and an update time", func(t *testing.T) {
		t.Parallel()

		updatedAfter := time.Date(2026, 12, 5, 10, 30, 0, 0, time.UTC)
		filter := &interfaces.A2ATaskFilter{
			OwnerId:        "caller-1",
			ConversationId: lo.ToPtr("ctx-1"),
			State:          lo.ToPtr(interfaces.A2ATaskStateCanceled),
			UpdatedAfter:   &updatedAfter,
			Offset:         10,
			Limit:          5,
		}

		t.Run("Should page the owner's a2a_task jobs narrowed the same way", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, &job_requests.ListJobsRequest{
				Kind:           job_enums.JobKindA2ATask,
				OwnerId:        "caller-1",
				ConversationId: lo.ToPtr("ctx-1"),
				State:          lo.ToPtr(job_enums.JobStateCanceled),
				UpdatedAfter:   &updatedAfter,
				Offset:         10,
				Limit:          5,
			}, mapper.ToListJobsRequest(filter))
		})
	})
}
