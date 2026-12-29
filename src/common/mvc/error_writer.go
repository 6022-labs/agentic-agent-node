package mvc

import (
	"encoding/json"
	stderrors "errors"
	"net/http"
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

// ErrorWriter writes and logs every error response; a server fault logs its cause and never writes it to the body.
type ErrorWriter struct {
	logger *zap.Logger
}

func NewErrorWriter(logger *zap.Logger) *ErrorWriter {
	return &ErrorWriter{logger: logger}
}

func (w *ErrorWriter) Write(ctx fiber.Ctx, err error) error {
	if fiberError, ok := err.(*fiber.Error); ok {
		code := w.fiberErrorCode(fiberError.Code)
		return w.write(ctx, fiberError.Code, code, fiber.Map{"code": code, "message": fiberError.Message}, nil)
	}
	classified := errors.NewClassifiedError(err)
	return w.write(ctx, classified.Status, classified.Code, classified.Body, classified.Cause)
}

// WriteBody writes an error response whose body shape a protocol fixes (the x402 402) and logs it like Write.
func (w *ErrorWriter) WriteBody(ctx fiber.Ctx, status int, code string, body any) error {
	return w.write(ctx, status, code, body, nil)
}

// WriteJsonRpc answers a JSON-RPC 2.0 error with HTTP 200, as the JSON-RPC binding requires, and logs it like Write.
func (w *ErrorWriter) WriteJsonRpc(ctx fiber.Ctx, id json.RawMessage, err error) error {
	return w.WriteWrappedJsonRpc(ctx, id, err, func(response *JsonRpcErrorResponse) any { return response })
}

// WriteWrappedJsonRpc is WriteJsonRpc for an envelope that carries the JSON-RPC error inside its own body.
func (w *ErrorWriter) WriteWrappedJsonRpc(
	ctx fiber.Ctx,
	id json.RawMessage,
	err error,
	wrap func(response *JsonRpcErrorResponse) any,
) error {
	// Payment stays an HTTP 402, as x402 over JSON-RPC requires.
	var paymentRequiredError *errors.PaymentRequiredError
	if stderrors.As(err, &paymentRequiredError) {
		return w.Write(ctx, paymentRequiredError)
	}
	rpcErr, metadata, cause := w.toJsonRpc(err)
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	body := JsonRpcErrorResponse{
		JsonRpc: "2.0",
		Id:      id,
		Error: JsonRpcErrorBody{
			Code:    rpcErr.Code,
			Message: rpcErr.Message,
			Data: []JsonRpcErrorInfo{
				{Type: errorInfoType, Reason: rpcErr.Reason, Domain: rpcErr.Domain, Metadata: metadata},
			},
		},
	}
	if err := ctx.Status(fiber.StatusOK).JSON(wrap(&body)); err != nil {
		return err
	}
	w.log(ctx, fiber.StatusOK, rpcErr.Reason, cause, rpcErr.Code == errors.JsonRpcInternalError)
	return nil
}

// toJsonRpc maps a domain error to its JSON-RPC code; a protocol JsonRpcError passes through as is.
func (w *ErrorWriter) toJsonRpc(err error) (*errors.JsonRpcError, map[string]string, error) {
	// appDomain names the reasons this service defines; a protocol JsonRpcError carries its own.
	const appDomain = "agentic.6022.io"
	switch e := err.(type) {
	case *errors.JsonRpcError:
		return e, nil, nil
	case *errors.ValidationError:
		return errors.NewJsonRpcError(errors.JsonRpcInvalidParams, appDomain, "INVALID_PARAMS", e.Message),
			map[string]string{"field": e.Field}, nil
	case *errors.BadRequestError:
		code := errors.JsonRpcInvalidRequest
		if e.Code == "invalid_json" {
			code = errors.JsonRpcParseError
		}
		return errors.NewJsonRpcError(code, appDomain, w.reason(e.Code), e.Message), nil, nil
	case *errors.UnauthorizedError:
		return errors.NewJsonRpcError(
			errors.JsonRpcInvalidRequest,
			appDomain,
			w.reason(e.Code),
			e.Message,
		), nil, nil
	case *errors.ForbiddenError:
		return errors.NewJsonRpcError(errors.JsonRpcInvalidRequest, appDomain, w.reason(e.Code), e.Message), nil, nil
	case *errors.NotFoundError:
		return errors.NewJsonRpcError(
			errors.JsonRpcInvalidParams,
			appDomain,
			w.reason(e.Code),
			e.Message,
		), nil, nil
	case *errors.ConflictError:
		return errors.NewJsonRpcError(
			errors.JsonRpcInvalidParams,
			appDomain,
			w.reason(e.Code),
			e.Message,
		), nil, nil
	case *errors.UnavailableError:
		return errors.NewJsonRpcError(
			errors.JsonRpcInternalError,
			appDomain,
			w.reason(e.Code),
			e.Message,
		), nil, e.Cause
	case *errors.InternalError:
		return errors.NewJsonRpcError(
			errors.JsonRpcInternalError,
			appDomain,
			w.reason(e.Code),
			e.Message,
		), nil, e.Cause
	case *fiber.Error:
		return errors.NewJsonRpcError(
			errors.JsonRpcInvalidRequest,
			appDomain,
			w.reason(w.fiberErrorCode(e.Code)),
			e.Message,
		), nil, nil
	default:
		return w.toJsonRpc(errors.NewInternalError("internal_error", err))
	}
}

// reason turns a snake_case code into the UPPER_SNAKE ErrorInfo reason.
func (w *ErrorWriter) reason(code string) string {
	return strings.ToUpper(code)
}

func (w *ErrorWriter) write(ctx fiber.Ctx, status int, code string, body any, cause error) error {
	if err := ctx.Status(status).JSON(body); err != nil {
		return err
	}
	w.log(ctx, status, code, cause, status >= fiber.StatusInternalServerError)
	return nil
}

// log records one error response; failed (a server-side fault) logs at error level, a rejection at warn.
func (w *ErrorWriter) log(ctx fiber.Ctx, status int, code string, cause error, failed bool) {
	// 404s are routine probes and would drown the log.
	if status == fiber.StatusNotFound {
		return
	}
	fields := []zap.Field{
		zap.String("method", ctx.Method()),
		zap.String("path", ctx.OriginalURL()),
		zap.Int("status", status),
		zap.String("code", code),
		zap.ByteString("response", ctx.Response().Body()),
		zap.NamedError("cause", cause),
	}
	if failed {
		w.logger.Error("request failed", fields...)
	} else {
		w.logger.Warn("request rejected", fields...)
	}
}

// fiberErrorCode turns a status into a snake_case code ("Request Entity Too Large" → request_entity_too_large).
func (w *ErrorWriter) fiberErrorCode(status int) string {
	text := http.StatusText(status)
	if text == "" {
		return "http_error"
	}
	return strings.ReplaceAll(strings.ToLower(text), " ", "_")
}
