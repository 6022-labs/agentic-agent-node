package responses_test

import (
	"encoding/json"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	"github.com/stretchr/testify/assert"
)

func a2aSendMessageRequest(contextId string) *requests.HandleA2AMessageRequest {
	return &requests.HandleA2AMessageRequest{
		Request: a2a.Request{
			JsonRpc: "2.0",
			Id:      json.RawMessage(`"1"`),
			Method:  a2a.MethodSendMessage,
			Params: a2a.Params{
				Message: a2a.Message{
					MessageId: "m-1",
					Role:      a2a.RoleUser,
					Parts:     []a2a.Part{{Text: "hello"}},
					ContextId: contextId,
				},
			},
		},
	}
}

func TestWhenMappingATurnToAnA2AResponse(t *testing.T) {
	t.Parallel()

	t.Run("Given a completed turn", func(t *testing.T) {
		t.Parallel()

		request := a2aSendMessageRequest("")
		result := &interfaces.ResponseTurnResult{ConversationKey: "conv-new", Completed: true, Reply: "hi there"}

		t.Run("Should return a ProtoJSON agent message on the turn's conversation", func(t *testing.T) {
			t.Parallel()

			response := &responses.HandleA2AMessageResponse{}
			response.FromTurn(request, result)

			assert.Equal(t, "2.0", response.Response.JsonRpc)
			sendMessageResult, ok := response.Response.Result.(*a2a.SendMessageResult)
			if assert.True(t, ok) && assert.NotNil(t, sendMessageResult.Message) {
				message := sendMessageResult.Message
				assert.Equal(t, a2a.RoleAgent, message.Role)
				assert.Equal(t, "conv-new", message.ContextId)
				assert.NotEmpty(t, message.MessageId)
				assert.Equal(t, []a2a.Part{{Text: "hi there"}}, message.Parts)
			}
		})

		t.Run("Should flag the turn as served", func(t *testing.T) {
			t.Parallel()

			response := &responses.HandleA2AMessageResponse{}
			response.FromTurn(request, result)

			assert.True(t, response.TurnServed)
		})

		t.Run("Should echo the request id verbatim", func(t *testing.T) {
			t.Parallel()

			response := &responses.HandleA2AMessageResponse{}
			response.FromTurn(request, result)

			encoded, err := json.Marshal(response)

			assert.NoError(t, err)
			var decoded struct {
				Response struct {
					Id json.RawMessage `json:"id"`
				} `json:"response"`
			}
			assert.NoError(t, json.Unmarshal(encoded, &decoded))
			assert.JSONEq(t, `"1"`, string(decoded.Response.Id))
		})
	})

	t.Run("Given an incomplete turn", func(t *testing.T) {
		t.Parallel()

		request := a2aSendMessageRequest("ctx-1")
		result := &interfaces.ResponseTurnResult{ConversationKey: "ctx-1"}

		t.Run("Should answer an empty text part, still served", func(t *testing.T) {
			t.Parallel()

			response := &responses.HandleA2AMessageResponse{}
			response.FromTurn(request, result)

			assert.True(t, response.TurnServed)
			if sendMessageResult, ok := response.Response.Result.(*a2a.SendMessageResult); assert.True(t, ok) {
				assert.Equal(t, []a2a.Part{{Text: ""}}, sendMessageResult.Message.Parts)
			}
		})
	})
}
