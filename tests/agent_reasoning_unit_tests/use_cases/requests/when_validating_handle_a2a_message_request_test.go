package requests_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/stretchr/testify/assert"
)

func validA2ARequest() *requests.HandleA2AMessageRequest {
	return &requests.HandleA2AMessageRequest{
		Request: a2a.Request{
			JsonRpc: "2.0",
			Id:      json.RawMessage(`"1"`),
			Method:  a2a.MethodSendMessage,
			Params: a2a.Params{
				Message: a2a.Message{
					MessageId: "m-1",
					Role:      "ROLE_USER",
					Parts:     []a2a.Part{{Text: "hi"}},
				},
			},
		},
	}
}

func assertJsonRpcCode(t *testing.T, err error, code int) {
	t.Helper()
	var rpcErr *apperrors.JsonRpcError
	if assert.ErrorAs(t, err, &rpcErr) {
		assert.Equal(t, code, rpcErr.Code)
	}
}

func assertValidationField(t *testing.T, err error, field string) {
	t.Helper()
	var validationErr *apperrors.ValidationError
	if assert.ErrorAs(t, err, &validationErr) {
		assert.Equal(t, field, validationErr.Field)
	}
}

func TestWhenValidatingHandleA2AMessageEnvelope(t *testing.T) {
	t.Parallel()

	t.Run("Given jsonrpc is not 2.0", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse the envelope as an invalid request", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.JsonRpc = "1.0"

			assertJsonRpcCode(t, req.ValidateEnvelope(), apperrors.JsonRpcInvalidRequest)
		})
	})

	t.Run("Given no id", func(t *testing.T) {
		t.Parallel()

		for name, id := range map[string]json.RawMessage{"missing": nil, "null": json.RawMessage(`null`)} {
			t.Run("Should refuse a "+name+" id as an invalid request", func(t *testing.T) {
				t.Parallel()

				req := validA2ARequest()
				req.Id = id

				assertJsonRpcCode(t, req.ValidateEnvelope(), apperrors.JsonRpcInvalidRequest)
			})
		}
	})

	t.Run("Given an A2A-Version other than 1.0", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse the version as unsupported", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Version = "0.3"

			assertJsonRpcCode(t, req.ValidateEnvelope(), a2a.VersionNotSupported)
		})
	})

	t.Run("Given an A2A 0.3 method name", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as an unsupported version, not an unknown method", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Method = "message/send"

			assertJsonRpcCode(t, req.ValidateEnvelope(), a2a.VersionNotSupported)
		})
	})

	t.Run("Given no A2A-Version and a 1.0 method", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept the request as A2A 1.0", func(t *testing.T) {
			t.Parallel()

			assert.NoError(t, validA2ARequest().ValidateEnvelope())
		})
	})

	t.Run("Given A2A-Version 1.0", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept the request", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Version = "1.0"

			assert.NoError(t, req.ValidateEnvelope())
		})
	})
}

func TestWhenValidatingHandleA2AMessageRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given a message without text", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject on the params.message field", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Params.Message.Parts = []a2a.Part{{Text: "  "}}

			assertValidationField(t, req.ValidateAndSanitize(), "params.message")
		})
	})

	t.Run("Given a message without messageId", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject on the messageId field", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Params.Message.MessageId = ""

			assertValidationField(t, req.ValidateAndSanitize(), "params.message.messageId")
		})
	})

	t.Run("Given a message not from the user", func(t *testing.T) {
		t.Parallel()

		for _, role := range []string{"", "ROLE_AGENT"} {
			t.Run("Should reject role "+role+" on the role field", func(t *testing.T) {
				t.Parallel()

				req := validA2ARequest()
				req.Params.Message.Role = role

				assertValidationField(t, req.ValidateAndSanitize(), "params.message.role")
			})
		}
	})

	t.Run("Given the A2A 0.3 role spelling user", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept it as ROLE_USER", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Params.Message.Role = "user"

			assert.NoError(t, req.ValidateAndSanitize())
		})
	})

	t.Run("Given a file or data part", func(t *testing.T) {
		t.Parallel()

		parts := map[string]a2a.Part{
			"url":  {Url: "https://example.com/a.pdf"},
			"raw":  {Raw: json.RawMessage(`"aGk="`)},
			"data": {Data: json.RawMessage(`{"a":1}`)},
		}
		for name, part := range parts {
			t.Run("Should refuse a "+name+" part as an unsupported content type", func(t *testing.T) {
				t.Parallel()

				req := validA2ARequest()
				req.Params.Message.Parts = append(req.Params.Message.Parts, part)

				assertJsonRpcCode(t, req.ValidateAndSanitize(), a2a.ContentTypeNotSupported)
			})
		}
	})

	t.Run("Given a text part whose unset oneof fields are null", func(t *testing.T) {
		t.Parallel()

		t.Run("Should still read it as text", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Params.Message.Parts = []a2a.Part{{
				Text: "hi", Raw: json.RawMessage(`null`), Data: json.RawMessage(` null `),
			}}

			assert.NoError(t, req.ValidateAndSanitize())
		})
	})

	t.Run("Given a padded taskId", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept it trimmed, leaving the task lookup to the use case", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Params.Message.TaskId = "  t-1  "

			assert.NoError(t, req.ValidateAndSanitize())
			assert.Equal(t, "t-1", req.Params.Message.TaskId)
		})
	})

	t.Run("Given a contextId longer than the conversation key column", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject on the params.message.contextId field", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Params.Message.ContextId = strings.Repeat("k", interfaces.ConversationKeyMaxLength+1)

			assertValidationField(t, req.ValidateAndSanitize(), "params.message.contextId")
		})
	})

	t.Run("Given a padded messageId", func(t *testing.T) {
		t.Parallel()

		t.Run("Should trim the messageId", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Params.Message.MessageId = " m-1 "

			assert.NoError(t, req.ValidateAndSanitize())
			assert.Equal(t, "m-1", req.Params.Message.MessageId)
		})
	})

	t.Run("Given a padded contextId", func(t *testing.T) {
		t.Parallel()

		t.Run("Should trim the contextId", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Params.Message.ContextId = " ctx-1 "

			assert.NoError(t, req.ValidateAndSanitize())
			assert.Equal(t, "ctx-1", req.Params.Message.ContextId)
		})
	})

	t.Run("Given a fully populated request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should pass validation", func(t *testing.T) {
			t.Parallel()

			assert.NoError(t, validA2ARequest().ValidateAndSanitize())
		})
	})
}
