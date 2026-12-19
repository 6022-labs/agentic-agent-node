package runtime_common_mvc

import "github.com/gofiber/fiber/v3"

const InternalReadinessEndpoint = "/internal/ready"

// ReadinessController answers only once bootstrap is done: the runtime does not listen before.
type ReadinessController struct{}

func NewReadinessController() *ReadinessController {
	return &ReadinessController{}
}

func (c *ReadinessController) RegisterRoutes(app fiber.Router) {
	app.Get(InternalReadinessEndpoint, c.Get)
}

// Get answers as soon as the runtime serves.
// @Summary Runtime readiness
// @Description Answers only once the runtime has finished its bootstrap.
// @Tags Internal
// @Success 204
// @Router /internal/ready [get]
func (c *ReadinessController) Get(ctx fiber.Ctx) error {
	return ctx.SendStatus(fiber.StatusNoContent)
}
