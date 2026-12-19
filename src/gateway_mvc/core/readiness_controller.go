package core

import (
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/use_cases"
	"github.com/gofiber/fiber/v3"
)

const ReadinessEndpoint = "/ready"

type ReadinessController struct {
	getReadiness *use_cases.GetReadiness
	errorWriter  *mvc.ErrorWriter
}

func NewReadinessController(
	getReadiness *use_cases.GetReadiness,
	errorWriter *mvc.ErrorWriter,
) *ReadinessController {
	return &ReadinessController{getReadiness: getReadiness, errorWriter: errorWriter}
}

func (c *ReadinessController) RegisterUnauthenticatedRoutes(app fiber.Router) {
	app.Get(ReadinessEndpoint, c.Get)
}

func (c *ReadinessController) RegisterAuthenticatedRoutes(_ fiber.Router) {}

// Get answers once the node can serve requests.
// @Summary Readiness
// @Description Fails until the runtime has finished its bootstrap, unlike /health.
// @Tags Health
// @Produce json
// @Success 200 {object} responses.GetReadinessResponse
// @Failure 502 {object} errors.UnavailableError "runtime_unavailable"
// @Router /ready [get]
func (c *ReadinessController) Get(ctx fiber.Ctx) error {
	resp, err := c.getReadiness.Execute(ctx.Context())
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	// 200, not 204: Railway's health check accepts nothing else.
	return ctx.JSON(resp)
}
