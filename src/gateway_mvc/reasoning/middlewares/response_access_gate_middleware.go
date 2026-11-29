package middlewares

import (
	"context"
	"strings"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	core_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/payment/services/interfaces"
	metrics_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway_mvc/metrics/interfaces"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

const (
	PaymentRequiredHeader  = "PAYMENT-REQUIRED"
	PaymentSignatureHeader = "PAYMENT-SIGNATURE"
	PaymentResponseHeader  = "PAYMENT-RESPONSE"

	bearerPrefix = "Bearer "

	// NotBillableLocal is set by a handler whose 2xx served nothing billable: no settlement, nonce released.
	NotBillableLocal = "x402_not_billable"
)

// ResponseAccessGateMiddleware executes the runtime's verdict; it holds no policy of its own.
type ResponseAccessGateMiddleware struct {
	logger                     *zap.Logger
	jwtValidator               core_interfaces.JwtValidatorInterface
	paymentReceiveAccessClient gateway_interfaces.PaymentReceiveAccessClientInterface
	x402FacilitatorClient      gateway_interfaces.X402FacilitatorClientInterface
	paymentMetrics             metrics_interfaces.PaymentMetricsInterface
	errorWriter                *mvc.ErrorWriter
}

func NewResponseAccessGateMiddleware(
	logger *zap.Logger,
	jwtValidator core_interfaces.JwtValidatorInterface,
	paymentReceiveAccessClient gateway_interfaces.PaymentReceiveAccessClientInterface,
	x402FacilitatorClient gateway_interfaces.X402FacilitatorClientInterface,
	paymentMetrics metrics_interfaces.PaymentMetricsInterface,
	errorWriter *mvc.ErrorWriter,
) *ResponseAccessGateMiddleware {
	return &ResponseAccessGateMiddleware{
		logger:                     logger,
		jwtValidator:               jwtValidator,
		paymentReceiveAccessClient: paymentReceiveAccessClient,
		x402FacilitatorClient:      x402FacilitatorClient,
		paymentMetrics:             paymentMetrics,
		errorWriter:                errorWriter,
	}
}

func (m *ResponseAccessGateMiddleware) Handle(ctx fiber.Ctx) error {
	decision, err := m.paymentReceiveAccessClient.Authorize(
		ctx.Context(),
		m.jwtAddress(ctx),
		ctx.Get(PaymentSignatureHeader),
	)
	if err != nil {
		// This route is unauthenticated and the runtime's text can carry schema detail.
		return m.errorWriter.Write(
			ctx,
			apperrors.NewUnavailableError("access_decision_unavailable", "the access decision is unavailable", err),
		)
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
		served, err := m.settle(ctx, decision)
		if !served {
			m.releaseNonce(ctx, decision)
		}
		return err
	default:
		return m.paymentRequired(ctx, decision)
	}
}

// unserved is an error status, or a 2xx the handler flagged as not billable.
func (m *ResponseAccessGateMiddleware) unserved(ctx fiber.Ctx) bool {
	notBillable, _ := ctx.Locals(NotBillableLocal).(bool)
	return notBillable || ctx.Response().StatusCode() >= fiber.StatusBadRequest
}

// jwtAddress returns the bearer's proven address, or "" when there is no usable token.
func (m *ResponseAccessGateMiddleware) jwtAddress(ctx fiber.Ctx) string {
	header := ctx.Get(fiber.HeaderAuthorization)
	if !strings.HasPrefix(header, bearerPrefix) {
		return ""
	}
	token := strings.TrimSpace(header[len(bearerPrefix):])
	if len(token) == 0 {
		return ""
	}
	address, err := m.jwtValidator.Verify(token)
	if err != nil {
		return ""
	}
	return address.Hex()
}

// settle reports whether the caller got the answer, which is exactly when the payment settled.
func (m *ResponseAccessGateMiddleware) settle(
	ctx fiber.Ctx,
	decision *models.ExternalPaymentReceiveAccessDecision,
) (bool, error) {
	settlement := decision.Settlement
	if settlement == nil {
		return false, m.errorWriter.Write(
			ctx,
			apperrors.NewUnavailableError("access_decision_unavailable", "payable decision carried no settlement", nil),
		)
	}
	payload, err := x402.DecodePaymentPayload(ctx.Get(PaymentSignatureHeader))
	if err != nil {
		m.logger.Error("payment signature the runtime accepted failed to decode", zap.Error(err))
		decision.ErrorCode = "malformed_payment_signature"
		return false, m.paymentRequired(ctx, decision)
	}

	// The payer takes the identity role the JWT fills on other routes.
	ctx.SetContext(helpers.ContextWithCallerId(ctx.Context(), decision.Payer))

	verifyResponse, err := m.x402FacilitatorClient.Verify(
		ctx.Context(),
		settlement.FacilitatorBaseUrl,
		payload,
		&settlement.Requirements,
	)
	if err != nil {
		return false, m.errorWriter.Write(
			ctx,
			apperrors.NewUnavailableError("facilitator_unavailable", "the payment facilitator is unavailable", err),
		)
	}
	if !verifyResponse.IsValid {
		decision.ErrorCode = verifyResponse.InvalidReason
		return false, m.paymentRequired(ctx, decision)
	}

	if err := ctx.Next(); err != nil {
		return false, err
	}
	if m.unserved(ctx) {
		return false, nil
	}

	settleResponse, err := m.x402FacilitatorClient.Settle(
		ctx.Context(),
		settlement.FacilitatorBaseUrl,
		payload,
		&settlement.Requirements,
	)
	if err != nil || !settleResponse.Success {
		m.paymentMetrics.RecordRejected(ctx.Context(), settlement.Network)
		if err != nil {
			m.logger.Error("x402 settlement failed", zap.Error(err))
		} else {
			m.logger.Error("x402 settlement rejected", zap.String("reason", settleResponse.ErrorReason))
		}
		// The caller wasn't charged, so they must not receive the response.
		ctx.Response().ResetBody()
		decision.ErrorCode = "settlement_failed"
		return false, m.paymentRequired(ctx, decision)
	}
	m.paymentMetrics.RecordSettled(ctx.Context(), settlement.Network)

	encoded, err := x402.EncodeBase64Json(settleResponse)
	if err != nil {
		m.logger.Error("failed to encode settle response", zap.Error(err))
		return true, nil
	}
	ctx.Set(PaymentResponseHeader, encoded)
	return true, nil
}

// releaseNonce lets the caller retry an unserved request with the same signature; a failure only logs.
func (m *ResponseAccessGateMiddleware) releaseNonce(
	ctx fiber.Ctx,
	decision *models.ExternalPaymentReceiveAccessDecision,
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

// paymentRequired wraps the runtime's advertised requirements in the spec 402.
func (m *ResponseAccessGateMiddleware) paymentRequired(
	ctx fiber.Ctx,
	decision *models.ExternalPaymentReceiveAccessDecision,
) error {
	accepts := decision.Accepts
	if accepts == nil {
		accepts = []x402.PaymentRequirements{}
	}
	body := &x402.PaymentRequired{
		X402Version: x402.Version,
		Resource: x402.ResourceInfo{
			Url:         ctx.BaseURL() + ctx.OriginalURL(),
			Description: "Agent inference turn",
			MimeType:    fiber.MIMEApplicationJSON,
		},
		Accepts: accepts,
		Error:   decision.ErrorCode,
	}
	if encoded, err := x402.EncodeBase64Json(body); err == nil {
		ctx.Set(PaymentRequiredHeader, encoded)
	}
	return m.errorWriter.WriteBody(ctx, fiber.StatusPaymentRequired, decision.ErrorCode, body)
}
