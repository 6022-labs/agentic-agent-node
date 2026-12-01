package use_cases

import (
	"context"
	"strings"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/repositories"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/responses"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
)

// AuthorizePaymentReceiveAccess is method-neutral; x402 is the only method with an evaluator today.
type AuthorizePaymentReceiveAccess struct {
	x402PaymentReceivePolicyEvaluator payment_interfaces.X402PaymentReceivePolicyEvaluatorInterface
	paymentReceiveNonceRepository     repositories.PaymentReceiveNonceRepositoryInterface
}

func NewAuthorizePaymentReceiveAccess(
	x402PaymentReceivePolicyEvaluator payment_interfaces.X402PaymentReceivePolicyEvaluatorInterface,
	paymentReceiveNonceRepository repositories.PaymentReceiveNonceRepositoryInterface,
) *AuthorizePaymentReceiveAccess {
	return &AuthorizePaymentReceiveAccess{
		x402PaymentReceivePolicyEvaluator: x402PaymentReceivePolicyEvaluator,
		paymentReceiveNonceRepository:     paymentReceiveNonceRepository,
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
	if decision.Nonce == nil {
		return responses.ToAuthorizePaymentReceiveAccessResponse(decision), nil
	}

	claimed, err := u.claimNonce(ctx, decision)
	if err != nil {
		return nil, err
	}
	if !claimed {
		return responses.ToAuthorizePaymentReceiveAccessResponse(&payment_interfaces.PaymentReceiveAccessDecision{
			Outcome:   enums.PaymentReceiveAccessOutcomePaymentRequired,
			ErrorCode: "payment_signature_already_used",
			Accepts:   decision.Accepts,
		}), nil
	}
	return responses.ToAuthorizePaymentReceiveAccessResponse(decision), nil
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
