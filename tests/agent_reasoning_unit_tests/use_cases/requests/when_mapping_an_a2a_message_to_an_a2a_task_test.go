package requests_test

import (
	"encoding/json"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"

	payment_enums "github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingAnA2AMessageToAnA2ATask(t *testing.T) {
	t.Parallel()

	t.Run("Given no returnImmediately configuration", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not ask for a task", func(t *testing.T) {
			t.Parallel()

			assert.False(t, a2aSendMessageRequest("").ReturnsImmediately())
		})
	})

	t.Run("Given returnImmediately set", func(t *testing.T) {
		t.Parallel()

		t.Run("Should ask for a task", func(t *testing.T) {
			t.Parallel()

			req := a2aSendMessageRequest("")
			req.Params.Configuration = &a2a.SendMessageConfiguration{ReturnImmediately: true}

			assert.True(t, req.ReturnsImmediately())
		})
	})

	t.Run("Given an unpaid message with padded text parts", func(t *testing.T) {
		t.Parallel()

		req := a2aSendMessageRequest("ctx-1", a2a.Part{Text: " hello"}, a2a.Part{Text: " world "})

		t.Run(
			"Should keep the caller's task in its conversation, submitted, with the trimmed text and no payment",
			func(t *testing.T) {
				t.Parallel()

				assert.Equal(t, &interfaces.A2ATask{
					Id:             "task-1",
					OwnerId:        "0xcaller",
					ConversationId: "ctx-1",
					State:          interfaces.A2ATaskStateSubmitted,
					Input: interfaces.A2ATaskInput{
						Inputs: []interfaces.A2ATaskMessage{{Role: "user", Content: "hello world"}},
					},
				}, req.ToA2ATask("task-1", "0xcaller", "ctx-1"))
			},
		)
	})

	t.Run("Given a paid message", func(t *testing.T) {
		t.Parallel()

		req := a2aSendMessageRequest("", a2a.Part{Text: "hello"})
		req.Payment = &requests.TurnPaymentRequest{
			Method:       payment_enums.PaymentMethodX402,
			Payload:      json.RawMessage(`{"x402Version":2}`),
			Requirements: json.RawMessage(`{"network":"eip155:80002"}`),
		}

		t.Run("Should keep the verified payment on the task to settle once done", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, &interfaces.A2ATaskPayment{
				Method:       payment_enums.PaymentMethodX402,
				Payload:      json.RawMessage(`{"x402Version":2}`),
				Requirements: json.RawMessage(`{"network":"eip155:80002"}`),
			}, req.ToA2ATask("task-1", "0xcaller", "ctx-1").Input.Payment)
		})
	})
}
