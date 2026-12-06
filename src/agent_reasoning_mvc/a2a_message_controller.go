package agent_reasoning_mvc

import (
	"encoding/json"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/gofiber/fiber/v3"
)

const InternalA2AMessageEndpoint = "/internal/a2a"

type A2AMessageController struct {
	handleA2AMessage use_cases.HandleA2AMessageInterface
	errorWriter      *mvc.ErrorWriter
}

func NewA2AMessageController(
	handleA2AMessage use_cases.HandleA2AMessageInterface,
	errorWriter *mvc.ErrorWriter,
) *A2AMessageController {
	return &A2AMessageController{handleA2AMessage: handleA2AMessage, errorWriter: errorWriter}
}

func (c *A2AMessageController) RegisterRoutes(app fiber.Router) {
	app.Post(InternalA2AMessageEndpoint, c.Handle)
}

// @Summary Internal A2A JSON-RPC call
// @Description JSON-RPC 2.0, A2A v1.0: SendMessage runs one agent turn, settling its payment if any, or queues it as a
// @Description task with returnImmediately; GetTask, ListTasks and CancelTask serve the caller's own tasks; streaming,
// @Description push notifications and the extended card are unsupported. JSON-RPC failures come back in response
// @Description with HTTP 200.
// @Tags Internal
// @Accept json
// @Produce json
// @Param A2A-Version header string false "A2A protocol version; only 1.0 is served"
// @Param request body requests.HandleA2AMessageRequest true "JSON-RPC request and verified payment"
// @Success 200 {object} responses.HandleA2AMessageResponse "JSON-RPC answer, whether a turn ran, payment receipt"
// @Failure 402 {object} errors.PaymentRequiredError "settlement_failed or payment_authorization_expired"
// @Security CallerId
// @Router /internal/a2a [post]
func (c *A2AMessageController) Handle(ctx fiber.Ctx) error {
	body := new(requests.HandleA2AMessageRequest)
	if err := json.Unmarshal(ctx.Body(), body); err != nil {
		return c.fail(ctx, nil, apperrors.NewBadRequestError("invalid_request", "the body is not a JSON-RPC request"))
	}
	body.Version = ctx.Get(a2a.VersionHeader)
	resp, err := c.handleA2AMessage.Execute(ctx.Context(), body)
	if err != nil {
		return c.fail(ctx, body.Id, err)
	}
	return ctx.JSON(resp)
}

// fail answers a JSON-RPC error in the response envelope, no turn served; a payment refusal stays an HTTP 402.
func (c *A2AMessageController) fail(ctx fiber.Ctx, id json.RawMessage, err error) error {
	return c.errorWriter.WriteWrappedJsonRpc(ctx, id, err, func(response *mvc.JsonRpcErrorResponse) any {
		return fiber.Map{"response": response, "turnServed": false}
	})
}
