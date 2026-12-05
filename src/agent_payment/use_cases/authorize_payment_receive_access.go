package use_cases

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/repositories"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/responses"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"go.uber.org/zap"
)

// AuthorizePaymentReceiveAccess is method-neutral; x402 is the only method with an evaluator today.
type AuthorizePaymentReceiveAccess struct {
	logger                             *zap.Logger
	x402PaymentReceivePolicyEvaluator  payment_interfaces.X402PaymentReceivePolicyEvaluatorInterface
	paymentReceiveSettlementStrategies payment_interfaces.PaymentReceiveSettlementStrategiesInterface
	paymentReceiveNonceRepository      repositories.PaymentReceiveNonceRepositoryInterface
}

func NewAuthorizePaymentReceiveAccess(
	logger *zap.Logger,
	x402PaymentReceivePolicyEvaluator payment_interfaces.X402PaymentReceivePolicyEvaluatorInterface,
	paymentReceiveSettlementStrategies payment_interfaces.PaymentReceiveSettlementStrategiesInterface,
	paymentReceiveNonceRepository repositories.PaymentReceiveNonceRepositoryInterface,
) *AuthorizePaymentReceiveAccess {
	return &AuthorizePaymentReceiveAccess{
		logger:                             logger,
		x402PaymentReceivePolicyEvaluator:  x402PaymentReceivePolicyEvaluator,
		paymentReceiveSettlementStrategies: paymentReceiveSettlementStrategies,
		paymentReceiveNonceRepository:      paymentReceiveNonceRepository,
	}
}

func (u *AuthorizePaymentReceiveAccess) Execute(
	ctx context.Context,
	request *requests.AuthorizePaymentReceiveAccessRequest,
) (*responses.AuthorizePaymentReceiveAccessResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	decision, err := u.x402PaymentReceivePolicyEvaluator.Evaluate(
		ctx,
		&payment_interfaces.PaymentReceiveAccessCredentials{
			Address:          request.Address,
			AddressProof:     u.addressProof(request),
			PaymentSignature: request.PaymentSignature,
		},
	)
	if err != nil {
		return nil, err
	}
	if decision.Nonce != nil {
		claimed, err := u.claimNonce(ctx, decision)
		if err != nil {
			return nil, err
		}
		if !claimed {
			return u.paymentRequired(decision, "payment_signature_already_used"), nil
		}
	}
	if decision.Payment == nil {
		return responses.ToAuthorizePaymentReceiveAccessResponse(decision), nil
	}

	// Verified after the claim, so a replay never reaches the facilitator.
	err = u.verify(ctx, decision.Payment)
	var paymentRequiredError *apperrors.PaymentRequiredError
	if errors.As(err, &paymentRequiredError) {
		u.releaseNonce(ctx, decision)
		return u.paymentRequired(decision, paymentRequiredError.Code), nil
	}
	if err != nil {
		u.releaseNonce(ctx, decision)
		return nil, err
	}
	return responses.ToAuthorizePaymentReceiveAccessResponse(decision), nil
}

func (u *AuthorizePaymentReceiveAccess) verify(
	ctx context.Context,
	payment *payment_interfaces.PaymentReceivePayment,
) error {
	paymentReceiveSettlementStrategy, ok := u.paymentReceiveSettlementStrategies.For(payment.Method)
	if !ok {
		return apperrors.NewInternalError(
			"access_evaluation_failed",
			errors.New("no settlement strategy for payment method "+payment.Method.String()),
		)
	}
	return paymentReceiveSettlementStrategy.Verify(ctx, payment)
}

// releaseNonce lets a caller refused before any work retry with the same signature.
func (u *AuthorizePaymentReceiveAccess) releaseNonce(
	ctx context.Context,
	decision *payment_interfaces.PaymentReceiveAccessDecision,
) {
	if decision.Nonce == nil {
		return
	}
	err := u.paymentReceiveNonceRepository.DeleteByPayerAndNonce(
		context.WithoutCancel(ctx),
		strings.ToLower(decision.Payer),
		decision.Nonce.Value,
	)
	if err != nil {
		u.logger.Error("failed to release payment nonce", zap.Error(err))
	}
}

func (u *AuthorizePaymentReceiveAccess) paymentRequired(
	decision *payment_interfaces.PaymentReceiveAccessDecision,
	errorCode string,
) *responses.AuthorizePaymentReceiveAccessResponse {
	return responses.ToAuthorizePaymentReceiveAccessResponse(&payment_interfaces.PaymentReceiveAccessDecision{
		Outcome:   enums.PaymentReceiveAccessOutcomePaymentRequired,
		ErrorCode: errorCode,
		Accepts:   decision.Accepts,
	})
}

func (u *AuthorizePaymentReceiveAccess) addressProof(
	request *requests.AuthorizePaymentReceiveAccessRequest,
) *payment_interfaces.PaymentReceiveAddressProof {
	if request.AddressProof == nil {
		return nil
	}
	return &payment_interfaces.PaymentReceiveAddressProof{
		Nonce:     request.AddressProof.Nonce,
		ExpiresAt: *request.AddressProof.ExpiresAt,
	}
}

// expiredNonceGrace keeps a row past its expiry: the verifier still accepts a signature during its last second.
const expiredNonceGrace = time.Minute

// claimNonce purges long-expired nonces first: the evaluator refuses their signatures, so those rows guard nothing.
func (u *AuthorizePaymentReceiveAccess) claimNonce(
	ctx context.Context,
	decision *payment_interfaces.PaymentReceiveAccessDecision,
) (bool, error) {
	if err := u.paymentReceiveNonceRepository.DeleteExpired(ctx, time.Now().Add(-expiredNonceGrace)); err != nil {
		return false, apperrors.NewInternalError("access_evaluation_failed", err)
	}
	claimed, err := u.paymentReceiveNonceRepository.Claim(ctx, &models.PaymentReceiveNonce{
		Payer:     strings.ToLower(decision.Payer),
		Nonce:     decision.Nonce.Value,
		ExpiresAt: decision.Nonce.ExpiresAt,
	})
	if err != nil {
		return false, apperrors.NewInternalError("access_evaluation_failed", err)
	}
	return claimed, nil
}
