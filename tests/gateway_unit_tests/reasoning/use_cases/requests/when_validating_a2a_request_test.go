package requests_test

import (
	"encoding/json"
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/stretchr/testify/assert"
)

func validA2ARequest() *requests.A2ARequest {
	return &requests.A2ARequest{
		JsonRpc: "2.0",
		Id:      json.RawMessage(`"1"`),
		Method:  requests.A2AMethodSendMessage,
		Params: requests.A2AMessageSendParams{
			Message: requests.A2AMessage{
				MessageId: "m-1",
				Role:      "ROLE_USER",
				Parts:     []requests.A2APart{{Text: "hi"}},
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

func TestWhenValidatingA2AEnvelope(t *testing.T) {
	t.Parallel()

	t.Run("Given jsonrpc is not 2.0", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as an invalid request", func(t *testing.T) {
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

		t.Run("Should refuse it as an unsupported version", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Version = "0.3"

			assertJsonRpcCode(t, req.ValidateEnvelope(), requests.A2AVersionNotSupported)
		})
	})

	t.Run("Given an A2A 0.3 method name", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as an unsupported version, not an unknown method", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Method = "message/send"

			assertJsonRpcCode(t, req.ValidateEnvelope(), requests.A2AVersionNotSupported)
		})
	})

	t.Run("Given no A2A-Version and a 1.0 method", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept it", func(t *testing.T) {
			t.Parallel()

			assert.NoError(t, validA2ARequest().ValidateEnvelope())
		})
	})

	t.Run("Given A2A-Version 1.0", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept it", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Version = "1.0"

			assert.NoError(t, req.ValidateEnvelope())
		})
	})
}

func TestWhenValidatingA2ARequest(t *testing.T) {
	t.Parallel()

	t.Run("Given a message without text", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject on the params.message field", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Params.Message.Parts = []requests.A2APart{{Text: "  "}}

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

	t.Run("Given the A2A 0.3 role spelling", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept it", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Params.Message.Role = "user"

			assert.NoError(t, req.ValidateAndSanitize())
		})
	})

	t.Run("Given a file or data part", func(t *testing.T) {
		t.Parallel()

		parts := map[string]requests.A2APart{
			"url":  {Url: "https://example.com/a.pdf"},
			"raw":  {Raw: json.RawMessage(`"aGk="`)},
			"data": {Data: json.RawMessage(`{"a":1}`)},
		}
		for name, part := range parts {
			t.Run("Should refuse a "+name+" part as an unsupported content type", func(t *testing.T) {
				t.Parallel()

				req := validA2ARequest()
				req.Params.Message.Parts = append(req.Params.Message.Parts, part)

				assertJsonRpcCode(t, req.ValidateAndSanitize(), requests.A2AContentTypeNotSupported)
			})
		}
	})

	t.Run("Given a text part whose unset oneof fields are null", func(t *testing.T) {
		t.Parallel()

		t.Run("Should still read it as text", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Params.Message.Parts = []requests.A2APart{{
				Text: "hi", Raw: json.RawMessage(`null`), Data: json.RawMessage(` null `),
			}}

			assert.NoError(t, req.ValidateAndSanitize())
		})
	})

	t.Run("Given a taskId", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as a task that does not exist", func(t *testing.T) {
			t.Parallel()

			req := validA2ARequest()
			req.Params.Message.TaskId = "t-1"

			assertJsonRpcCode(t, req.ValidateAndSanitize(), requests.A2ATaskNotFound)
		})
	})

	t.Run("Given a padded contextId", func(t *testing.T) {
		t.Parallel()

		t.Run("Should trim it", func(t *testing.T) {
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
