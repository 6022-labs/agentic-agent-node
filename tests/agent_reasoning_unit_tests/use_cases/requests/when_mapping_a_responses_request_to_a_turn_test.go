package requests_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingAResponsesRequestToATurn(t *testing.T) {
	t.Parallel()

	t.Run("Given a previous_response_id and a conversation", func(t *testing.T) {
		t.Parallel()

		request := &requests.CreateResponseRequest{
			PreviousResponseId: " resp-1 ",
			Conversation:       &requests.ConversationRef{Id: "conv-1"},
			Input:              []requests.InputMessage{{Role: "user", Content: "hello"}},
		}

		t.Run("Should key the turn on the previous_response_id", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, "resp-1", request.ToTurn().ConversationKey)
		})
	})

	t.Run("Given only a conversation", func(t *testing.T) {
		t.Parallel()

		request := &requests.CreateResponseRequest{
			Conversation: &requests.ConversationRef{Id: " conv-1 "},
			Input:        []requests.InputMessage{{Role: "user", Content: "hello"}},
		}

		t.Run("Should key the turn on the conversation", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, "conv-1", request.ToTurn().ConversationKey)
		})
	})

	t.Run("Given instructions, a model and inputs", func(t *testing.T) {
		t.Parallel()

		request := &requests.CreateResponseRequest{
			Model:        "gpt",
			Instructions: "be nice",
			Input: []requests.InputMessage{
				{Type: "message", Role: "user", Content: "hello"},
				{Role: "assistant", Content: "hi"},
			},
		}

		t.Run("Should carry them onto the turn", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, &interfaces.ResponseTurn{
				Model:        "gpt",
				Instructions: "be nice",
				Inputs: []interfaces.ResponseTurnInput{
					{Role: "user", Content: "hello"},
					{Role: "assistant", Content: "hi"},
				},
			}, request.ToTurn())
		})
	})
}
