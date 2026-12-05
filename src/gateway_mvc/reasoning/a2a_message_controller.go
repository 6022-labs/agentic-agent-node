package reasoning

import (
	"encoding/json"
	"errors"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	payment_models "github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mvc/reasoning/middlewares"
	"github.com/gofiber/fiber/v3"
)

const A2AMessageEndpoint = "/a2a"

type A2AMessageController struct {
	sendA2AMessage               use_cases.SendA2AMessageInterface
	responseAccessGateMiddleware *middlewares.ResponseAccessGateMiddleware
	errorWriter                  *mvc.ErrorWriter
}

func NewA2AMessageController(
	sendA2AMessage use_cases.SendA2AMessageInterface,
	responseAccessGateMiddleware *middlewares.ResponseAccessGateMiddleware,
	errorWriter *mvc.ErrorWriter,
) *A2AMessageController {
	return &A2AMessageController{
		sendA2AMessage:               sendA2AMessage,
		responseAccessGateMiddleware: responseAccessGateMiddleware,
		errorWriter:                  errorWriter,
	}
}

// RegisterUnauthenticatedRoutes mounts /a2a behind the same x402 gate as /responses.
func (c *A2AMessageController) RegisterUnauthenticatedRoutes(app fiber.Router) {
	app.Post(A2AMessageEndpoint, c.responseAccessGateMiddleware.Handle, c.Handle)
}

func (c *A2AMessageController) RegisterAuthenticatedRoutes(_ fiber.Router) {}

// Handle flags anything but a served turn as not billable, so the x402 gate never settles it.
// @Summary A2A JSON-RPC endpoint
// @Description JSON-RPC 2.0, A2A v1.0: SendMessage runs one inference turn; ListTasks, GetTask and CancelTask answer
// @Description an agent that keeps no tasks; streaming, push notifications and the extended card are unsupported.
// @Description x402-gated like /responses. Failures are JSON-RPC errors with HTTP 200; payment stays HTTP 402.
// @Tags A2A
// @Accept json
// @Produce json
// @Param Authorization header string false "Bearer JWT; a caller the policy lets in free needs no payment"
// @Param PAYMENT-SIGNATURE header string false "x402 v2 payment payload (base64 JSON)"
// @Param SIGN-IN-WITH-X header string false "x402 sign-in-with-x proof (base64 JSON); proves a wallet for a free price"
// @Param A2A-Version header string false "A2A protocol version; only 1.0 is served"
// @Param request body requests.A2ARequest true "JSON-RPC request"
// @Success 200 {object} responses.A2AResponse "result (SendMessageResult, ListTasksResult) or a JSON-RPC error"
// @Failure 402 {object} x402.PaymentRequired "settlement_failed if unsettled; extensions offer sign-in-with-x"
// @Failure 502 {object} errors.UnavailableError "access_decision_unavailable or facilitator_unavailable"
// @Header 200 {string} PAYMENT-RESPONSE "base64 x402 settle response, paid SendMessage only"
// @Header 402 {string} PAYMENT-REQUIRED "base64 x402 payment requirements"
// @Router /a2a [post]
func (c *A2AMessageController) Handle(ctx fiber.Ctx) error {
	raw := ctx.Body()
	if !json.Valid(raw) {
		return c.fail(ctx, nil, apperrors.NewBadRequestError("invalid_json", "the body is not valid JSON"))
	}
	body := new(requests.A2ARequest)
	if err := json.Unmarshal(raw, body); err != nil {
		return c.fail(ctx, nil, apperrors.NewBadRequestError("invalid_request", "the body is not a JSON-RPC request"))
	}
	// Query first so the header wins when both are sent.
	if err := ctx.Bind().Query(body); err != nil {
		return c.fail(ctx, body.Id, apperrors.NewBadRequestError("invalid_request", "the A2A-Version is unreadable"))
	}
	if err := ctx.Bind().Header(body); err != nil {
		return c.fail(ctx, body.Id, apperrors.NewBadRequestError("invalid_request", "the A2A-Version is unreadable"))
	}
	body.Payment, _ = ctx.Locals(middlewares.VerifiedPaymentLocal).(*payment_models.ExternalPaymentReceivePayment)
	resp, err := c.sendA2AMessage.Execute(ctx.Context(), body)
	if err != nil {
		return c.fail(ctx, body.Id, err)
	}
	if !resp.Billable {
		ctx.Locals(middlewares.NotBillableLocal, true)
	}
	ctx.Locals(middlewares.PaymentReceiptLocal, resp.PaymentReceipt)
	return ctx.JSON(resp)
}

// fail flags the call not billable for the x402 gate, then writes the JSON-RPC error.
func (c *A2AMessageController) fail(ctx fiber.Ctx, id json.RawMessage, err error) error {
	ctx.Locals(middlewares.NotBillableLocal, true)
	var paymentRequiredError *apperrors.PaymentRequiredError
	if errors.As(err, &paymentRequiredError) {
		ctx.Locals(middlewares.PaymentRequiredLocal, paymentRequiredError)
	}
	return c.errorWriter.WriteJsonRpc(ctx, id, err)
}
