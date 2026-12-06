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

// Handle relays the call to the runtime and flags anything but a served turn as not billable for the x402 gate.
// @Summary A2A JSON-RPC endpoint
// @Description JSON-RPC 2.0, A2A v1.0: SendMessage runs one inference turn, or queues it as a task with
// @Description returnImmediately; GetTask, ListTasks and CancelTask serve the caller's own tasks; streaming,
// @Description push notifications and the extended card are unsupported.
// @Description x402-gated like /responses. Failures are JSON-RPC errors with HTTP 200; payment stays HTTP 402.
// @Tags A2A
// @Accept json
// @Produce json
// @Param Authorization header string false "Bearer JWT; a caller the policy lets in free needs no payment"
// @Param PAYMENT-SIGNATURE header string false "x402 v2 payment payload (base64 JSON)"
// @Param SIGN-IN-WITH-X header string false "x402 sign-in-with-x proof (base64 JSON); proves a wallet for a free price"
// @Param A2A-Version header string false "A2A protocol version; only 1.0 is served"
// @Param request body a2a.Request true "JSON-RPC request"
// @Success 200 {object} a2a.Response "result (SendMessageResult, ListTasksResult) or a JSON-RPC error"
// @Failure 402 {object} x402.PaymentRequired "settlement_failed if unsettled; extensions offer sign-in-with-x"
// @Failure 502 {object} errors.UnavailableError "access_decision_unavailable or facilitator_unavailable"
// @Header 200 {string} PAYMENT-RESPONSE "base64 x402 settle response, paid SendMessage only"
// @Header 402 {string} PAYMENT-REQUIRED "base64 x402 payment requirements"
// @Router /a2a [post]
func (c *A2AMessageController) Handle(ctx fiber.Ctx) error {
	request := &requests.SendA2AMessageRequest{Body: ctx.Body()}
	// Query first so the header wins when both are sent.
	if err := ctx.Bind().Query(request); err != nil {
		return c.fail(ctx, request, apperrors.NewBadRequestError("invalid_request", "the A2A-Version is unreadable"))
	}
	if err := ctx.Bind().Header(request); err != nil {
		return c.fail(ctx, request, apperrors.NewBadRequestError("invalid_request", "the A2A-Version is unreadable"))
	}
	request.Payment, _ = ctx.Locals(middlewares.VerifiedPaymentLocal).(*payment_models.ExternalPaymentReceivePayment)
	resp, err := c.sendA2AMessage.Execute(ctx.Context(), request)
	if err != nil {
		return c.fail(ctx, request, err)
	}
	if !resp.TurnServed {
		ctx.Locals(middlewares.NotBillableLocal, true)
	}
	ctx.Locals(middlewares.PaymentReceiptLocal, resp.PaymentReceipt)
	ctx.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)
	return ctx.Status(fiber.StatusOK).Send(resp.Body)
}

// fail flags the call not billable for the x402 gate, then writes the JSON-RPC error.
func (c *A2AMessageController) fail(ctx fiber.Ctx, request *requests.SendA2AMessageRequest, err error) error {
	ctx.Locals(middlewares.NotBillableLocal, true)
	var paymentRequiredError *apperrors.PaymentRequiredError
	if errors.As(err, &paymentRequiredError) {
		ctx.Locals(middlewares.PaymentRequiredLocal, paymentRequiredError)
	}
	return c.errorWriter.WriteJsonRpc(ctx, request.JsonRpcId(), err)
}
