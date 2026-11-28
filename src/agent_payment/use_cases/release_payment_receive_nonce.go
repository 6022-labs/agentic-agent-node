package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
)

// ReleasePaymentReceiveNonce frees a claimed nonce after its request failed, so the caller may retry it.
type ReleasePaymentReceiveNonce struct {
	paymentReceiveNonceRepository repositories.PaymentReceiveNonceRepositoryInterface
}

func NewReleasePaymentReceiveNonce(
	paymentReceiveNonceRepository repositories.PaymentReceiveNonceRepositoryInterface,
) *ReleasePaymentReceiveNonce {
	return &ReleasePaymentReceiveNonce{paymentReceiveNonceRepository: paymentReceiveNonceRepository}
}

func (u *ReleasePaymentReceiveNonce) Execute(
	ctx context.Context,
	request *requests.ReleasePaymentReceiveNonceRequest,
) error {
	if err := request.ValidateAndSanitize(); err != nil {
		return err
	}
	if err := u.paymentReceiveNonceRepository.DeleteByPayerAndNonce(ctx, request.Payer, request.Nonce); err != nil {
		return apperrors.NewInternalError("release_payment_receive_nonce_failed", err)
	}
	return nil
}
