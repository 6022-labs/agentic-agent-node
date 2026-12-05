package middlewares

import (
	"context"
	"encoding/json"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/responses"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

const (
	PaymentRequiredHeader  = "PAYMENT-REQUIRED"
	PaymentSignatureHeader = "PAYMENT-SIGNATURE"
	PaymentResponseHeader  = "PAYMENT-RESPONSE"

	// NotBillableLocal is set by a handler whose 2xx served nothing billable: no settlement, nonce released.
	NotBillableLocal    = "x402_not_billable"
	PaymentReceiptLocal = "x402_payment_receipt"
	// VerifiedPaymentLocal is the payment for the handler to send the runtime, which settles it.
	VerifiedPaymentLocal = "x402_verified_payment"
	// PaymentRequiredLocal is the *errors.PaymentRequiredError a handler answered, for the gate to rewrite as x402.
	PaymentRequiredLocal = "x402_payment_required_error"
)

// ResponseAccessGateMiddleware speaks x402 for the runtime, which decides access and verifies and settles payments.
type ResponseAccessGateMiddleware struct {
	logger                     *zap.Logger
	authorizeCallerAccess      use_cases.AuthorizeCallerAccessInterface
	paymentReceiveAccessClient gateway_interfaces.PaymentReceiveAccessClientInterface
	errorWriter                *mvc.ErrorWriter
}

func NewResponseAccessGateMiddleware(
	logger *zap.Logger,
	authorizeCallerAccess use_cases.AuthorizeCallerAccessInterface,
	paymentReceiveAccessClient gateway_interfaces.PaymentReceiveAccessClientInterface,
	errorWriter *mvc.ErrorWriter,
) *ResponseAccessGateMiddleware {
	return &ResponseAccessGateMiddleware{
		logger:                     logger,
		authorizeCallerAccess:      authorizeCallerAccess,
		paymentReceiveAccessClient: paymentReceiveAccessClient,
		errorWriter:                errorWriter,
	}
}

func (m *ResponseAccessGateMiddleware) Handle(ctx fiber.Ctx) error {
	decision, err := m.authorizeCallerAccess.Execute(ctx.Context(), &requests.AuthorizeCallerAccessRequest{
		RoutePath:        ctx.Route().Path,
		Authorization:    ctx.Get(fiber.HeaderAuthorization),
		PaymentSignature: ctx.Get(PaymentSignatureHeader),
		SignInWithX:      ctx.Get(x402.SignInWithXHeader),
	})
	if err != nil {
		return m.errorWriter.Write(ctx, err)
	}

	switch decision.Outcome {
	case models.PaymentReceiveAccessOutcomeFree:
		ctx.SetContext(helpers.ContextWithCallerId(ctx.Context(), decision.Payer))
		err := ctx.Next()
		if err != nil || m.unserved(ctx) {
			m.releaseNonce(ctx, decision)
		}
		return err
	case models.PaymentReceiveAccessOutcomePayable:
		return m.servePaid(ctx, decision)
	default:
		return m.paymentRequired(ctx, decision)
	}
}

// unserved is an error status, or a 2xx the handler flagged as not billable.
func (m *ResponseAccessGateMiddleware) unserved(ctx fiber.Ctx) bool {
	notBillable, _ := ctx.Locals(NotBillableLocal).(bool)
	return notBillable || ctx.Response().StatusCode() >= fiber.StatusBadRequest
}

func (m *ResponseAccessGateMiddleware) servePaid(ctx fiber.Ctx, decision *responses.CallerAccessResponse) error {
	if decision.Payment == nil {
		m.releaseNonce(ctx, decision)
		return m.errorWriter.Write(
			ctx,
			apperrors.NewUnavailableError("access_decision_unavailable", "payable decision carried no payment", nil),
		)
	}

	// The payer takes the identity role the JWT fills on other routes.
	ctx.SetContext(helpers.ContextWithCallerId(ctx.Context(), decision.Payer))
	ctx.Locals(VerifiedPaymentLocal, decision.Payment)

	if err := ctx.Next(); err != nil {
		m.releaseNonce(ctx, decision)
		return err
	}
	if refusal, refused := ctx.Locals(PaymentRequiredLocal).(*apperrors.PaymentRequiredError); refused {
		// The turn ran: a freed nonce would let the signature replay it for free.
		if refusal.Code != apperrors.SettlementFailedCode {
			m.releaseNonce(ctx, decision)
		}
		ctx.Response().ResetBody()
		decision.ErrorCode = refusal.Code
		return m.paymentRequired(ctx, decision)
	}
	if m.unserved(ctx) {
		m.releaseNonce(ctx, decision)
		return nil
	}

	receipt, _ := ctx.Locals(PaymentReceiptLocal).(json.RawMessage)
	if len(receipt) == 0 {
		return nil
	}
	encoded, err := x402.EncodeBase64Json(receipt)
	if err != nil {
		m.logger.Error("failed to encode payment receipt", zap.Error(err))
		return nil
	}
	ctx.Set(PaymentResponseHeader, encoded)
	return nil
}

// releaseNonce lets the caller retry an unserved request with the same signature; a failure only logs.
func (m *ResponseAccessGateMiddleware) releaseNonce(
	ctx fiber.Ctx,
	decision *responses.CallerAccessResponse,
) {
	if len(decision.Nonce) == 0 {
		return
	}
	// The caller may have hung up; the claim must still be undone.
	releaseCtx := context.WithoutCancel(ctx.Context())
	if err := m.paymentReceiveAccessClient.Release(releaseCtx, decision.Payer, decision.Nonce); err != nil {
		m.logger.Error("failed to release payment nonce", zap.Error(err))
	}
}

// paymentRequired wraps the runtime's advertised requirements, and any sign-in challenge, in the spec 402.
func (m *ResponseAccessGateMiddleware) paymentRequired(
	ctx fiber.Ctx,
	decision *responses.CallerAccessResponse,
) error {
	accepts := decision.Accepts
	if accepts == nil {
		accepts = []x402.PaymentRequirements{}
	}
	body := &x402.PaymentRequired{
		X402Version: x402.Version,
		Resource: x402.ResourceInfo{
			Url:         decision.ResourceUrl,
			Description: "Agent inference turn",
			MimeType:    fiber.MIMEApplicationJSON,
		},
		Accepts: accepts,
		Error:   decision.ErrorCode,
	}
	if decision.SignInWithX != nil {
		body.SetSignInWithX(decision.SignInWithX)
	}
	if encoded, err := x402.EncodeBase64Json(body); err == nil {
		ctx.Set(PaymentRequiredHeader, encoded)
	}
	return m.errorWriter.WriteBody(ctx, fiber.StatusPaymentRequired, decision.ErrorCode, body)
}
