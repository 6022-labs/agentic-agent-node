package requests_test

import (
	"encoding/json"
	"testing"

	payment_enums "github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/stretchr/testify/assert"
)

// a2aTaskRequest drives a hello in ctx-1 for caller-1.
func a2aTaskRequest() *requests.HandleA2ATaskRequest {
	return &requests.HandleA2ATaskRequest{
		OwnerId:        "caller-1",
		ConversationId: "ctx-1",
		Inputs:         []requests.HandleA2ATaskInputRequest{{Role: "user", Content: "hello"}},
	}
}

func TestWhenMappingAnA2ATaskToATurn(t *testing.T) {
	t.Parallel()

	t.Run("Given an unpaid task", func(t *testing.T) {
		t.Parallel()

		t.Run("Should key the turn on the task's conversation with its inputs and no payment", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, &interfaces.ResponseTurn{
				ConversationKey: "ctx-1",
				Inputs:          []interfaces.ResponseTurnInput{{Role: "user", Content: "hello"}},
			}, a2aTaskRequest().ToTurn())
		})
	})

	t.Run("Given a paid task", func(t *testing.T) {
		t.Parallel()

		t.Run("Should hand the stored payment to the turn to settle", func(t *testing.T) {
			t.Parallel()

			req := a2aTaskRequest()
			req.Payment = &requests.TurnPaymentRequest{
				Method:       payment_enums.PaymentMethodX402,
				Payload:      json.RawMessage(`{"x402Version":2}`),
				Requirements: json.RawMessage(`{"network":"eip155:80002"}`),
			}

			assert.Equal(t, &payment_interfaces.PaymentReceivePayment{
				Method:       payment_enums.PaymentMethodX402,
				Payload:      json.RawMessage(`{"x402Version":2}`),
				Requirements: json.RawMessage(`{"network":"eip155:80002"}`),
			}, req.ToTurn().Payment)
		})
	})

	t.Run("Given a task with instructions and a model", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep them on the turn", func(t *testing.T) {
			t.Parallel()

			req := a2aTaskRequest()
			req.Instructions = "be brief"
			req.Model = "model-1"

			turn := req.ToTurn()

			assert.Equal(t, "be brief", turn.Instructions)
			assert.Equal(t, "model-1", turn.Model)
		})
	})
}
