package middlewares

import (
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/requests"
	"github.com/gofiber/fiber/v3"
)

// AuthenticationMiddleware attaches the caller behind a session token or an API key; use cases check permissions.
type AuthenticationMiddleware struct {
	authenticateCaller *use_cases.AuthenticateCaller
	errorWriter        *mvc.ErrorWriter
}

func NewAuthenticationMiddleware(
	authenticateCaller *use_cases.AuthenticateCaller,
	errorWriter *mvc.ErrorWriter,
) *AuthenticationMiddleware {
	return &AuthenticationMiddleware{authenticateCaller: authenticateCaller, errorWriter: errorWriter}
}

func (m *AuthenticationMiddleware) Handle(ctx fiber.Ctx) error {
	caller, err := m.authenticateCaller.Execute(ctx.Context(), &requests.AuthenticateCallerRequest{
		Authorization: ctx.Get(fiber.HeaderAuthorization),
	})
	if err != nil {
		return m.errorWriter.Write(ctx, err)
	}
	ctx.SetContext(helpers.ContextWithCaller(ctx.Context(), caller))
	return ctx.Next()
}
