package mappers_test

import (
	"encoding/json"
	"testing"

	job_models "github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job_reasoning/mappers"
	payment_enums "github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/responses"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingAnA2ATaskJob(t *testing.T) {
	t.Parallel()

	mapper := mappers.A2ATaskJobMapper{}

	t.Run("Given a claimed a2a_task job", func(t *testing.T) {
		t.Parallel()

		job := &job_models.Job{
			Id: "job-1",
			Input: `{"instructions":"be brief","model":"model-1","inputs":[{"role":"user","content":"hello"}],` +
				`"payment":{"method":"x402","payload":{"x402Version":2},"requirements":{"network":"eip155:8453"}}}`,
			OwnerId:        lo.ToPtr("caller-1"),
			ConversationId: lo.ToPtr("ctx-1"),
		}

		t.Run("Should ask to drive it as its owner in its conversation with its input and payment", func(t *testing.T) {
			t.Parallel()

			request, err := mapper.ToHandleA2ATaskRequest(job)

			assert.NoError(t, err)
			assert.Equal(t, &requests.HandleA2ATaskRequest{
				OwnerId:        "caller-1",
				ConversationId: "ctx-1",
				Instructions:   "be brief",
				Model:          "model-1",
				Inputs:         []requests.HandleA2ATaskInputRequest{{Role: "user", Content: "hello"}},
				Payment: &requests.TurnPaymentRequest{
					Method:       payment_enums.PaymentMethodX402,
					Payload:      json.RawMessage(`{"x402Version":2}`),
					Requirements: json.RawMessage(`{"network":"eip155:8453"}`),
				},
			}, request)
		})
	})

	t.Run("Given a job whose input is not JSON", func(t *testing.T) {
		t.Parallel()

		job := &job_models.Job{Id: "job-1", Input: "not json"}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			_, err := mapper.ToHandleA2ATaskRequest(job)

			assert.ErrorContains(t, err, "read job job-1 input")
		})
	})

	t.Run("Given a task's answer with a receipt", func(t *testing.T) {
		t.Parallel()

		response := &responses.HandleA2ATaskResponse{
			Completed:      true,
			Reply:          "answer",
			PaymentReceipt: json.RawMessage(`{"transaction":"0xabc"}`),
		}

		t.Run("Should write it as the job's JSON result", func(t *testing.T) {
			t.Parallel()

			encoded, err := mapper.ToResultJson(response)

			assert.NoError(t, err)
			assert.JSONEq(t, `{"completed":true,"reply":"answer","paymentReceipt":{"transaction":"0xabc"}}`, encoded)
		})
	})
}
