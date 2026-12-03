package agent_payment_mvc

import (
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/gofiber/fiber/v3"
)

const InternalPaymentTokensEndpoint = "/internal/config/payment-tokens"

// PaymentTokenController reads an ERC-20's metadata through the node's RPC; the gateway proxies the owner's calls here.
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

func (c *PaymentTokenController) RegisterRoutes(app fiber.Router) {
	app.Get(InternalPaymentTokensEndpoint, c.Get)
}

// Get returns the token's name, symbol, decimals and x402 transfer method.
// @Summary Internal get payment token
// @Tags Internal
// @Produce json
// @Param request query requests.GetPaymentTokenRequest true "CAIP-2 network and ERC-20 address"
// @Success 200 {object} responses.PaymentTokenResponse
// @Failure 400 {object} errors.ValidationError
// @Failure 502 {object} errors.UnavailableError "chain_rpc_unavailable"
// @Router /internal/config/payment-tokens [get]
func (c *PaymentTokenController) Get(ctx fiber.Ctx) error {
	req := &requests.GetPaymentTokenRequest{}
	if err := ctx.Bind().Query(req); err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	resp, err := c.getPaymentToken.Execute(ctx.Context(), req)
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(resp)
}
