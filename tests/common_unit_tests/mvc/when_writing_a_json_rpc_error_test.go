package mvc_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

type WhenWritingAJsonRpcErrorTestingSuite struct {
	sut  *mvc.ErrorWriter
	logs *observer.ObservedLogs
}

func WhenWritingAJsonRpcErrorBeforeEach(t *testing.T) *WhenWritingAJsonRpcErrorTestingSuite {
	core, logs := observer.New(zapcore.DebugLevel)
	return &WhenWritingAJsonRpcErrorTestingSuite{
		sut:  mvc.NewErrorWriter(zap.New(core)),
		logs: logs,
	}
}

func (s *WhenWritingAJsonRpcErrorTestingSuite) write(
	t *testing.T,
	id json.RawMessage,
	err error,
) (int, mvc.JsonRpcErrorResponse) {
	app := fiber.New()
	app.Post("/a2a", func(ctx fiber.Ctx) error {
		return s.sut.WriteJsonRpc(ctx, id, err)
	})

	resp, testErr := app.Test(httptest.NewRequest(http.MethodPost, "/a2a", nil))
	assert.NoError(t, testErr)
	body, readErr := io.ReadAll(resp.Body)
	assert.NoError(t, readErr)
	assert.NoError(t, resp.Body.Close())

	var decoded mvc.JsonRpcErrorResponse
	assert.NoError(t, json.Unmarshal(body, &decoded))
	return resp.StatusCode, decoded
}

func TestWhenWritingAJsonRpcError(t *testing.T) {
	t.Parallel()

	t.Run("Given a PaymentRequiredError", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer HTTP 402, as payment stays outside JSON-RPC", func(t *testing.T) {
			t.Parallel()

			suite := WhenWritingAJsonRpcErrorBeforeEach(t)

			status, _ := suite.write(
				t,
				json.RawMessage(`1`),
				apperrors.NewPaymentRequiredError("settlement_failed", "the payment could not be settled", nil),
			)

			assert.Equal(t, http.StatusPaymentRequired, status)
		})
	})

	t.Run("Given a protocol JsonRpcError", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer 200 with its code, the request id and an ErrorInfo", func(t *testing.T) {
			t.Parallel()

			suite := WhenWritingAJsonRpcErrorBeforeEach(t)

			status, body := suite.write(t, json.RawMessage(`"req-1"`),
				apperrors.NewJsonRpcError(-32001, "a2a-protocol.org", "TASK_NOT_FOUND", "task not found"))

			assert.Equal(t, http.StatusOK, status)
			assert.Equal(t, "2.0", body.JsonRpc)
			assert.JSONEq(t, `"req-1"`, string(body.Id))
			assert.Equal(t, -32001, body.Error.Code)
			assert.Equal(t, "task not found", body.Error.Message)
			if assert.Len(t, body.Error.Data, 1) {
				assert.Equal(t, "type.googleapis.com/google.rpc.ErrorInfo", body.Error.Data[0].Type)
				assert.Equal(t, "TASK_NOT_FOUND", body.Error.Data[0].Reason)
				assert.Equal(t, "a2a-protocol.org", body.Error.Data[0].Domain)
			}
		})
	})

	t.Run("Given no request id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer with a null id", func(t *testing.T) {
			t.Parallel()

			suite := WhenWritingAJsonRpcErrorBeforeEach(t)

			_, body := suite.write(t, nil, apperrors.NewBadRequestError("invalid_json", "bad"))

			assert.JSONEq(t, `null`, string(body.Id))
		})
	})

	t.Run("Given a domain error", func(t *testing.T) {
		t.Parallel()

		cases := map[string]struct {
			err  error
			code int
		}{
			"unparseable body": {apperrors.NewBadRequestError("invalid_json", "bad"), apperrors.JsonRpcParseError},
			"undecodable body": {
				apperrors.NewBadRequestError("invalid_request", "bad"),
				apperrors.JsonRpcInvalidRequest,
			},
			"validation": {
				apperrors.NewValidationError("params.message", "empty"),
				apperrors.JsonRpcInvalidParams,
			},
			"conflict": {
				apperrors.NewConflictError("conversation_unavailable", "taken"),
				apperrors.JsonRpcInvalidParams,
			},
			"not found": {apperrors.NewNotFoundError("agent_not_found", "none"), apperrors.JsonRpcInvalidParams},
			"unauthorized": {
				apperrors.NewUnauthorizedError("missing_caller_id", "who"),
				apperrors.JsonRpcInvalidRequest,
			},
			"forbidden": {
				apperrors.NewForbiddenError("permission_denied", "no"),
				apperrors.JsonRpcInvalidRequest,
			},
			"unavailable": {
				apperrors.NewUnavailableError("runtime_unavailable", "down", nil),
				apperrors.JsonRpcInternalError,
			},
			"internal":    {apperrors.NewInternalError("boom", nil), apperrors.JsonRpcInternalError},
			"plain error": {errors.New("raw"), apperrors.JsonRpcInternalError},
		}
		for name, tc := range cases {
			t.Run("Should map a "+name+" error to its JSON-RPC code on HTTP 200", func(t *testing.T) {
				t.Parallel()

				suite := WhenWritingAJsonRpcErrorBeforeEach(t)

				status, body := suite.write(t, json.RawMessage(`1`), tc.err)

				assert.Equal(t, http.StatusOK, status)
				assert.Equal(t, tc.code, body.Error.Code)
			})
		}

		t.Run("Should name the invalid field in the ErrorInfo metadata", func(t *testing.T) {
			t.Parallel()

			suite := WhenWritingAJsonRpcErrorBeforeEach(t)

			_, body := suite.write(t, json.RawMessage(`1`), apperrors.NewValidationError("params.message", "empty"))

			if assert.Len(t, body.Error.Data, 1) {
				assert.Equal(t, map[string]string{"field": "params.message"}, body.Error.Data[0].Metadata)
			}
		})

		t.Run("Should give a domain error's code as the UPPER_SNAKE reason", func(t *testing.T) {
			t.Parallel()

			suite := WhenWritingAJsonRpcErrorBeforeEach(t)

			_, body := suite.write(t, json.RawMessage(`1`),
				apperrors.NewConflictError("conversation_unavailable", "taken"))

			if assert.Len(t, body.Error.Data, 1) {
				assert.Equal(t, "CONVERSATION_UNAVAILABLE", body.Error.Data[0].Reason)
				assert.Equal(t, "agentic.6022.io", body.Error.Data[0].Domain)
			}
		})
	})

	t.Run("Given an internal error with a cause", func(t *testing.T) {
		t.Parallel()

		cause := errors.New("dial tcp 10.0.0.1: secret-host refused")

		t.Run("Should keep the cause out of the body", func(t *testing.T) {
			t.Parallel()

			suite := WhenWritingAJsonRpcErrorBeforeEach(t)

			_, body := suite.write(t, json.RawMessage(`1`), apperrors.NewInternalError("boom", cause))

			assert.Equal(t, apperrors.InternalErrorMessage, body.Error.Message)
			assert.NotContains(t, body.Error.Message, "secret-host")
		})

		t.Run("Should log it at error level with the cause", func(t *testing.T) {
			t.Parallel()

			suite := WhenWritingAJsonRpcErrorBeforeEach(t)

			suite.write(t, json.RawMessage(`1`), apperrors.NewInternalError("boom", cause))

			logs := suite.logs.All()
			if assert.Len(t, logs, 1) {
				assert.Equal(t, zapcore.ErrorLevel, logs[0].Level)
				assert.Contains(t, logs[0].ContextMap()["cause"], "secret-host")
			}
		})
	})

	t.Run("Given a caller-side error", func(t *testing.T) {
		t.Parallel()

		t.Run("Should log it at warn level", func(t *testing.T) {
			t.Parallel()

			suite := WhenWritingAJsonRpcErrorBeforeEach(t)

			suite.write(t, json.RawMessage(`1`), apperrors.NewValidationError("params.message", "empty"))

			logs := suite.logs.All()
			if assert.Len(t, logs, 1) {
				assert.Equal(t, zapcore.WarnLevel, logs[0].Level)
			}
		})
	})

	t.Run("Given an envelope to wrap the error in", func(t *testing.T) {
		t.Parallel()

		wrap := func(response *mvc.JsonRpcErrorResponse) any {
			return map[string]any{"response": response, "turnServed": false}
		}

		t.Run("Should answer HTTP 200 with the JSON-RPC error inside the envelope", func(t *testing.T) {
			t.Parallel()

			suite := WhenWritingAJsonRpcErrorBeforeEach(t)
			app := fiber.New()
			app.Post("/a2a", func(ctx fiber.Ctx) error {
				return suite.sut.WriteWrappedJsonRpc(
					ctx,
					json.RawMessage(`1`),
					apperrors.NewValidationError("params.message", "message must contain non-empty text"),
					wrap,
				)
			})

			resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/a2a", nil))

			assert.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			var decoded struct {
				Response   mvc.JsonRpcErrorResponse `json:"response"`
				TurnServed bool                     `json:"turnServed"`
			}
			assert.NoError(t, json.NewDecoder(resp.Body).Decode(&decoded))
			assert.Equal(t, apperrors.JsonRpcInvalidParams, decoded.Response.Error.Code)
			assert.JSONEq(t, `1`, string(decoded.Response.Id))
		})

		t.Run("Should still answer a PaymentRequiredError with HTTP 402", func(t *testing.T) {
			t.Parallel()

			suite := WhenWritingAJsonRpcErrorBeforeEach(t)
			app := fiber.New()
			app.Post("/a2a", func(ctx fiber.Ctx) error {
				return suite.sut.WriteWrappedJsonRpc(
					ctx,
					json.RawMessage(`1`),
					apperrors.NewPaymentRequiredError("settlement_failed", "the payment could not be settled", nil),
					wrap,
				)
			})

			resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/a2a", nil))

			assert.NoError(t, err)
			assert.Equal(t, http.StatusPaymentRequired, resp.StatusCode)
		})
	})
}
