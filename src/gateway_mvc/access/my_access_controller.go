package access

import (
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases"
	"github.com/gofiber/fiber/v3"
)

const MyAccessEndpoint = "/access/me"

type MyAccessController struct {
	getMyAccess *use_cases.GetMyAccess
	errorWriter *mvc.ErrorWriter
}

func NewMyAccessController(getMyAccess *use_cases.GetMyAccess, errorWriter *mvc.ErrorWriter) *MyAccessController {
	return &MyAccessController{getMyAccess: getMyAccess, errorWriter: errorWriter}
}

func (c *MyAccessController) RegisterUnauthenticatedRoutes(_ fiber.Router) {}

func (c *MyAccessController) RegisterAuthenticatedRoutes(app fiber.Router) {
	app.Get(MyAccessEndpoint, c.Get)
}

// Get returns what the caller may do.
// @Summary Get my access
// @Description Needs no permission. Before mint any signed-in wallet has every permission and role is empty.
// @Tags Access
// @Produce json
// @Success 200 {object} responses.MyAccessResponse
// @Failure 401 {object} errors.UnauthorizedError "missing or refused token or API key, or not_authorized"
// @Failure 502 {object} errors.UnavailableError "runtime_unavailable"
// @Security BearerAuth
// @Router /access/me [get]
func (c *MyAccessController) Get(ctx fiber.Ctx) error {
	response, err := c.getMyAccess.Execute(ctx.Context())
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(response)
}
