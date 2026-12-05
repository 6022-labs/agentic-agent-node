package responses_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/responses"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingATurnToAResponsesResponse(t *testing.T) {
	t.Parallel()

	t.Run("Given an incomplete turn", func(t *testing.T) {
		t.Parallel()

		request := &requests.CreateResponseRequest{}
		result := &interfaces.ResponseTurnResult{ConversationKey: "conv-1"}

		t.Run("Should return status=incomplete with no output", func(t *testing.T) {
			t.Parallel()

			response := &responses.CreateResponseResponse{}
			response.FromTurn(request, result)

			assert.Equal(t, "incomplete", response.Status)
			assert.NotNil(t, response.Output)
			assert.Empty(t, response.Output)
		})
	})

	t.Run("Given no previous_response_id", func(t *testing.T) {
		t.Parallel()

		request := &requests.CreateResponseRequest{}
		result := &interfaces.ResponseTurnResult{ConversationKey: "fresh-id", Completed: true, Reply: "hi"}

		t.Run("Should echo the turn's conversation key as the response id", func(t *testing.T) {
			t.Parallel()

			response := &responses.CreateResponseResponse{}
			response.FromTurn(request, result)

			assert.Equal(t, "fresh-id", response.Id)
			assert.Equal(t, "fresh-id", response.Conversation.Id)
			assert.Nil(t, response.PreviousResponseId)
		})
	})

	t.Run("Given a previous_response_id", func(t *testing.T) {
		t.Parallel()

		request := &requests.CreateResponseRequest{PreviousResponseId: "conv-1"}
		result := &interfaces.ResponseTurnResult{ConversationKey: "conv-1", Completed: true, Reply: "hi"}

		t.Run("Should echo the previous_response_id as the response id", func(t *testing.T) {
			t.Parallel()

			response := &responses.CreateResponseResponse{}
			response.FromTurn(request, result)

			if assert.NotNil(t, response.PreviousResponseId) {
				assert.Equal(t, "conv-1", *response.PreviousResponseId)
			}
		})
	})

	t.Run("Given a completed turn", func(t *testing.T) {
		t.Parallel()

		request := &requests.CreateResponseRequest{Model: "gpt", Metadata: map[string]string{"k": "v"}}
		result := &interfaces.ResponseTurnResult{ConversationKey: "conv-1", Completed: true, Reply: "hi there"}

		t.Run("Should surface the reply as an OpenAI output item", func(t *testing.T) {
			t.Parallel()

			response := &responses.CreateResponseResponse{}
			response.FromTurn(request, result)

			assert.Equal(t, "response", response.Object)
			assert.Equal(t, "completed", response.Status)
			assert.Equal(t, "gpt", response.Model)
			assert.Equal(t, map[string]string{"k": "v"}, response.Metadata)
			if assert.Len(t, response.Output, 1) {
				assert.Equal(t, "message", response.Output[0].Type)
				assert.Equal(t, "assistant", response.Output[0].Role)
				if assert.Len(t, response.Output[0].Content, 1) {
					assert.Equal(t, "output_text", response.Output[0].Content[0].Type)
					assert.Equal(t, "hi there", response.Output[0].Content[0].Text)
				}
			}
		})
	})
}
