package payment

import (
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	"github.com/gofiber/fiber/v3"
)

const PaymentTokensEndpoint = "/config/payment-tokens"

type PaymentTokenController struct {
	getPaymentToken *use_cases.GetPaymentToken
	errorWriter     *mvc.ErrorWriter
}

func NewPaymentTokenController(
	getPaymentToken *use_cases.GetPaymentToken,
	errorWriter *mvc.ErrorWriter,
) *PaymentTokenController {
	return &PaymentTokenController{getPaymentToken: getPaymentToken, errorWriter: errorWriter}
}

func (c *PaymentTokenController) RegisterUnauthenticatedRoutes(_ fiber.Router) {}

func (c *PaymentTokenController) RegisterAuthenticatedRoutes(app fiber.Router) {
	app.Get(PaymentTokensEndpoint, c.Get)
}

// Get returns an ERC-20's name, symbol, decimals and x402 transfer method, read through the node's RPC.
// @Summary Get payment token
// @Tags Config
// @Produce json
// @Param request query requests.GetPaymentTokenRequest true "CAIP-2 network and ERC-20 address"
// @Success 200 {object} responses.PaymentTokenResponse
// @Failure 400 {object} errors.ValidationError
// @Failure 401 {object} errors.UnauthorizedError "missing or refused token or API key, or not_authorized"
// @Failure 403 {object} errors.ForbiddenError "permission_denied"
// @Failure 502 {object} errors.UnavailableError "runtime_unavailable"
// @Security BearerAuth
// @Router /config/payment-tokens [get]
func (c *PaymentTokenController) Get(ctx fiber.Ctx) error {
	req := new(requests.GetPaymentTokenRequest)
	if err := ctx.Bind().Query(req); err != nil {
		return c.errorWriter.Write(ctx, apperrors.NewBadRequestError("invalid_query", err.Error()))
	}
	resp, err := c.getPaymentToken.Execute(ctx.Context(), req)
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(resp)
}
