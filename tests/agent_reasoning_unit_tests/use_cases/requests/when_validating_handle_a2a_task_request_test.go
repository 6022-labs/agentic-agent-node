package requests_test

import (
	"encoding/json"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingHandleA2ATaskRequest(t *testing.T) {
	t.Parallel()

	cases := []struct {
		given  string
		field  string
		mutate func(*requests.HandleA2ATaskRequest)
	}{
		{"a task with a blank owner id", "ownerId", func(r *requests.HandleA2ATaskRequest) { r.OwnerId = "  " }},
		{
			"a task without a conversation",
			"conversationId",
			func(r *requests.HandleA2ATaskRequest) { r.ConversationId = "" },
		},
		{
			"a task whose payment has no payload",
			"payment.payload",
			func(r *requests.HandleA2ATaskRequest) {
				r.Payment = &requests.TurnPaymentRequest{Method: "x402", Requirements: json.RawMessage(`{}`)}
			},
		},
	}
	for _, c := range cases {
		t.Run("Given "+c.given, func(t *testing.T) {
			t.Parallel()

			t.Run("Should return a ValidationError on the "+c.field+" field", func(t *testing.T) {
				t.Parallel()

				req := a2aTaskRequest()
				c.mutate(req)

				err := req.ValidateAndSanitize()

				var validationErr *apperrors.ValidationError
				if assert.ErrorAs(t, err, &validationErr) {
					assert.Equal(t, c.field, validationErr.Field)
				}
			})
		})
	}

	t.Run("Given a task with an owner in a conversation", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return no error and trim them", func(t *testing.T) {
			t.Parallel()

			req := a2aTaskRequest()
			req.OwnerId = " caller-1 "
			req.ConversationId = " ctx-1 "

			assert.NoError(t, req.ValidateAndSanitize())
			assert.Equal(t, "caller-1", req.OwnerId)
			assert.Equal(t, "ctx-1", req.ConversationId)
		})
	})
}
