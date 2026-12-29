package agent_access_mvc

import (
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/gofiber/fiber/v3"
)

const InternalCallerAccessEndpoint = "/internal/access/caller"

type CallerAccessController struct {
	getCallerAccess *use_cases.GetCallerAccess
	errorWriter     *mvc.ErrorWriter
}

func NewCallerAccessController(
	getCallerAccess *use_cases.GetCallerAccess,
	errorWriter *mvc.ErrorWriter,
) *CallerAccessController {
	return &CallerAccessController{getCallerAccess: getCallerAccess, errorWriter: errorWriter}
}

func (c *CallerAccessController) RegisterRoutes(app fiber.Router) {
	app.Post(InternalCallerAccessEndpoint, c.Get)
}

// Get returns what a wallet or an API key may do.
// @Summary Internal get caller access
// @Description Before mint any wallet has every permission.
// @Tags Internal
// @Accept json
// @Produce json
// @Param request body requests.GetCallerAccessRequest true "Wallet address or API key"
// @Success 200 {object} responses.GetCallerAccessResponse
// @Failure 400 {object} errors.ValidationError
// @Failure 401 {object} errors.UnauthorizedError "not_authorized, invalid_api_key or access_expired"
// @Failure 500 {object} errors.InternalError "access_lookup_failed"
// @Router /internal/access/caller [post]
func (c *CallerAccessController) Get(ctx fiber.Ctx) error {
	request := new(requests.GetCallerAccessRequest)
	if err := ctx.Bind().Body(request); err != nil {
		return c.errorWriter.Write(ctx, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}
	response, err := c.getCallerAccess.Execute(ctx.Context(), request)
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(response)
}
