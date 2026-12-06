package mappers

import (
	"encoding/json"
	"fmt"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	reasoning_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/responses"
	"github.com/samber/lo"
)

// A2ATaskJobMapper reads an a2a_task job as the A2A task to drive, and writes its result as the job's JSON.
type A2ATaskJobMapper struct{}

func (m A2ATaskJobMapper) ToHandleA2ATaskRequest(job *models.Job) (*requests.HandleA2ATaskRequest, error) {
	var input reasoning_interfaces.A2ATaskInput
	if err := json.Unmarshal([]byte(job.Input), &input); err != nil {
		return nil, fmt.Errorf("read job %s input: %w", job.Id, err)
	}
	request := &requests.HandleA2ATaskRequest{
		OwnerId:        lo.FromPtr(job.OwnerId),
		ConversationId: lo.FromPtr(job.ConversationId),
		Instructions:   input.Instructions,
		Model:          input.Model,
		Inputs: lo.Map(
			input.Inputs,
			func(message reasoning_interfaces.A2ATaskMessage, _ int) requests.HandleA2ATaskInputRequest {
				return requests.HandleA2ATaskInputRequest{Role: message.Role, Content: message.Content}
			},
		),
	}
	if input.Payment != nil {
		request.Payment = &requests.TurnPaymentRequest{
			Method:       input.Payment.Method,
			Payload:      input.Payment.Payload,
			Requirements: input.Payment.Requirements,
		}
	}
	return request, nil
}

// ToResultJson writes the result in the shape A2ATaskResult reads back.
func (m A2ATaskJobMapper) ToResultJson(response *responses.HandleA2ATaskResponse) (string, error) {
	encoded, err := json.Marshal(reasoning_interfaces.A2ATaskResult{
		Completed:      response.Completed,
		Reply:          response.Reply,
		PaymentReceipt: response.PaymentReceipt,
	})
	if err != nil {
		return "", fmt.Errorf("write task result: %w", err)
	}
	return string(encoded), nil
}
