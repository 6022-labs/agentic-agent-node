package reasoning

import (
	"errors"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	payment_models "github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mvc/reasoning/middlewares"
	"github.com/gofiber/fiber/v3"
)

const ResponsesEndpoint = "/responses"

type ResponseController struct {
	createResponse               use_cases.CreateResponseInterface
	responseAccessGateMiddleware *middlewares.ResponseAccessGateMiddleware
	errorWriter                  *mvc.ErrorWriter
}

func NewResponseController(
	createResponse use_cases.CreateResponseInterface,
	responseAccessGateMiddleware *middlewares.ResponseAccessGateMiddleware,
	errorWriter *mvc.ErrorWriter,
) *ResponseController {
	return &ResponseController{
		createResponse:               createResponse,
		responseAccessGateMiddleware: responseAccessGateMiddleware,
		errorWriter:                  errorWriter,
	}
}

// RegisterUnauthenticatedRoutes mounts /responses outside the JWT group, gated by the access chain.
func (c *ResponseController) RegisterUnauthenticatedRoutes(app fiber.Router) {
	app.Post(ResponsesEndpoint, c.responseAccessGateMiddleware.Handle, c.CreateResponse)
}

func (c *ResponseController) RegisterAuthenticatedRoutes(_ fiber.Router) {}

// CreateResponse runs the agent's inference loop for one turn.
// @Summary Create response
// @Description x402 v2 gated (PAYMENT-SIGNATURE header): callers sign exactly one entitled price; zero-price is free.
// @Tags Responses
// @Accept json
// @Produce json
// @Param Authorization header string false "Bearer JWT; a caller the policy lets in free needs no payment"
// @Param PAYMENT-SIGNATURE header string false "x402 v2 payment payload (base64 JSON), required unless free"
// @Param SIGN-IN-WITH-X header string false "x402 sign-in-with-x proof (base64 JSON); proves a wallet for a free price"
// @Param request body requests.CreateResponseRequest true "Conversation turn"
// @Success 200 {object} responses.Response
// @Failure 400 {object} errors.ValidationError
// @Failure 402 {object} x402.PaymentRequired "settlement_failed if unsettled; extensions offer sign-in-with-x"
// @Failure 409 {object} errors.ConflictError "conversation_unavailable, conversation_busy or agent_not_minted"
// @Failure 502 {object} errors.UnavailableError "access_decision_unavailable or facilitator_unavailable"
// @Header 200 {string} PAYMENT-RESPONSE "base64 x402 settle response, paid requests only"
// @Header 402 {string} PAYMENT-REQUIRED "base64 x402 payment requirements"
// @Router /responses [post]
func (c *ResponseController) CreateResponse(ctx fiber.Ctx) error {
	body := new(requests.CreateResponseRequest)
	if err := ctx.Bind().Body(body); err != nil {
		return c.errorWriter.Write(ctx, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}
	body.Payment, _ = ctx.Locals(middlewares.VerifiedPaymentLocal).(*payment_models.ExternalPaymentReceivePayment)
	resp, err := c.createResponse.Execute(ctx.Context(), body)
	if err != nil {
		var paymentRequiredError *apperrors.PaymentRequiredError
		if errors.As(err, &paymentRequiredError) {
			ctx.Locals(middlewares.PaymentRequiredLocal, paymentRequiredError)
		}
		return c.errorWriter.Write(ctx, err)
	}
	ctx.Locals(middlewares.PaymentReceiptLocal, resp.PaymentReceipt)
	return ctx.JSON(resp)
}
