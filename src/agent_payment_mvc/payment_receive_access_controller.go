package agent_payment_mvc

import (
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/gofiber/fiber/v3"
)

const (
	InternalPaymentReceiveAccessEndpoint        = "/internal/payment/receive/access"
	InternalPaymentReceiveAccessReleaseEndpoint = "/internal/payment/receive/access/release"
)

type PaymentReceiveAccessController struct {
	authorizePaymentReceiveAccess *use_cases.AuthorizePaymentReceiveAccess
	releasePaymentReceiveNonce    *use_cases.ReleasePaymentReceiveNonce
	errorWriter                   *mvc.ErrorWriter
}

func NewPaymentReceiveAccessController(
	authorizePaymentReceiveAccess *use_cases.AuthorizePaymentReceiveAccess,
	releasePaymentReceiveNonce *use_cases.ReleasePaymentReceiveNonce,
	errorWriter *mvc.ErrorWriter,
) *PaymentReceiveAccessController {
	return &PaymentReceiveAccessController{
		authorizePaymentReceiveAccess: authorizePaymentReceiveAccess,
		releasePaymentReceiveNonce:    releasePaymentReceiveNonce,
		errorWriter:                   errorWriter,
	}
}

func (c *PaymentReceiveAccessController) RegisterRoutes(app fiber.Router) {
	app.Post(InternalPaymentReceiveAccessEndpoint, c.Authorize)
	app.Post(InternalPaymentReceiveAccessReleaseEndpoint, c.Release)
}

// Authorize decides whether the caller may reach a gated route; a payable verdict's payment is already verified.
// @Summary Internal authorize payment receive access
// @Tags Internal
// @Accept json
// @Produce json
// @Param request body requests.AuthorizePaymentReceiveAccessRequest true "Caller credentials"
// @Success 200 {object} responses.AuthorizePaymentReceiveAccessResponse
// @Failure 400 {object} errors.ValidationError
// @Failure 500 {object} errors.InternalError "access_evaluation_failed"
// @Failure 502 {object} errors.UnavailableError "collection_membership_unavailable or facilitator_unavailable"
// @Router /internal/payment/receive/access [post]
func (c *PaymentReceiveAccessController) Authorize(ctx fiber.Ctx) error {
	request := &requests.AuthorizePaymentReceiveAccessRequest{}
	if err := ctx.Bind().Body(request); err != nil {
		return c.errorWriter.Write(ctx, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	resp, err := c.authorizePaymentReceiveAccess.Execute(ctx.Context(), request)
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(resp)
}

// Release frees the nonce an authorization claimed, once the request it allowed has failed.
// @Summary Internal release a payment receive nonce
// @Tags Internal
// @Accept json
// @Param request body requests.ReleasePaymentReceiveNonceRequest true "Claimed nonce"
// @Success 204
// @Failure 400 {object} errors.ValidationError
// @Failure 500 {object} errors.InternalError "release_payment_receive_nonce_failed"
// @Router /internal/payment/receive/access/release [post]
func (c *PaymentReceiveAccessController) Release(ctx fiber.Ctx) error {
	request := &requests.ReleasePaymentReceiveNonceRequest{}
	if err := ctx.Bind().Body(request); err != nil {
		return c.errorWriter.Write(ctx, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	if err := c.releasePaymentReceiveNonce.Execute(ctx.Context(), request); err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.SendStatus(fiber.StatusNoContent)
}
