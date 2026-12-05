package requests_test

import (
	"encoding/json"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	"github.com/stretchr/testify/assert"
)

func a2aSendMessageRequest(contextId string, parts ...a2a.Part) *requests.HandleA2AMessageRequest {
	return &requests.HandleA2AMessageRequest{
		Request: a2a.Request{
			JsonRpc: "2.0",
			Id:      json.RawMessage(`"1"`),
			Method:  a2a.MethodSendMessage,
			Params: a2a.Params{
				Message: a2a.Message{MessageId: "m-1", Role: a2a.RoleUser, Parts: parts, ContextId: contextId},
			},
		},
	}
}

func TestWhenMappingAnA2AMessageToATurn(t *testing.T) {
	t.Parallel()

	t.Run("Given a contextId", func(t *testing.T) {
		t.Parallel()

		request := a2aSendMessageRequest("ctx-1", a2a.Part{Text: "hello"})

		t.Run("Should key the turn on the contextId", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, "ctx-1", request.ToTurn().ConversationKey)
		})
	})

	t.Run("Given no contextId", func(t *testing.T) {
		t.Parallel()

		request := a2aSendMessageRequest("", a2a.Part{Text: "hello"})

		t.Run("Should leave the conversation key empty so the turn starts one", func(t *testing.T) {
			t.Parallel()

			assert.Empty(t, request.ToTurn().ConversationKey)
		})
	})

	t.Run("Given several padded text parts", func(t *testing.T) {
		t.Parallel()

		request := a2aSendMessageRequest("", a2a.Part{Text: " hel"}, a2a.Part{Text: "lo "})

		t.Run("Should send their trimmed text as one user input", func(t *testing.T) {
			t.Parallel()

			assert.Equal(
				t,
				[]interfaces.ResponseTurnInput{{Role: "user", Content: "hello"}},
				request.ToTurn().Inputs,
			)
		})
	})
}
