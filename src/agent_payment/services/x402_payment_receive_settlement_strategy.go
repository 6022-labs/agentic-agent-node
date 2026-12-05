package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"time"

	metrics_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/metrics/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	runtime_common_settings "github.com/6022-labs/agentic-agent-node/src/runtime_common/settings"
	"github.com/samber/lo"
)

// x402DefaultInvalidReason names a refusal the facilitator gave no reason for.
const x402DefaultInvalidReason = "invalid_payment"

type X402PaymentReceiveSettlementStrategy struct {
	x402FacilitatorRequester payment_interfaces.X402FacilitatorRequesterInterface
	paymentMetrics           metrics_interfaces.PaymentMetricsInterface
	paymentReceiveSettings   *runtime_common_settings.PaymentReceiveSettings
}

func NewX402PaymentReceiveSettlementStrategy(
	x402FacilitatorRequester payment_interfaces.X402FacilitatorRequesterInterface,
	paymentMetrics metrics_interfaces.PaymentMetricsInterface,
	paymentReceiveSettings *runtime_common_settings.PaymentReceiveSettings,
) *X402PaymentReceiveSettlementStrategy {
	return &X402PaymentReceiveSettlementStrategy{
		x402FacilitatorRequester: x402FacilitatorRequester,
		paymentMetrics:           paymentMetrics,
		paymentReceiveSettings:   paymentReceiveSettings,
	}
}

func (s *X402PaymentReceiveSettlementStrategy) Method() enums.PaymentMethod {
	return enums.PaymentMethodX402
}

func (s *X402PaymentReceiveSettlementStrategy) Verify(
	ctx context.Context,
	payment *payment_interfaces.PaymentReceivePayment,
) error {
	payload, requirements, baseUrl, err := s.decode(payment)
	if err != nil {
		return err
	}
	verifyResponse, err := s.x402FacilitatorRequester.Verify(ctx, baseUrl, payload, requirements)
	if err != nil {
		return apperrors.NewUnavailableError(
			apperrors.FacilitatorUnavailableCode,
			"the payment facilitator is unavailable",
			err,
		)
	}
	if !verifyResponse.IsValid {
		s.paymentMetrics.RecordRejected(ctx, requirements.Network)
		return apperrors.NewPaymentRequiredError(
			lo.CoalesceOrEmpty(verifyResponse.InvalidReason, x402DefaultInvalidReason),
			"the payment facilitator refused the payment",
			nil,
		)
	}
	s.paymentMetrics.RecordVerified(ctx, requirements.Network)
	return nil
}

func (s *X402PaymentReceiveSettlementStrategy) SettleBy(
	payment *payment_interfaces.PaymentReceivePayment,
) (time.Time, error) {
	payload, _, _, err := s.decode(payment)
	if err != nil {
		return time.Time{}, err
	}
	validBefore, ok := new(big.Int).SetString(payload.ValidBefore(), 10)
	if !ok || !validBefore.IsInt64() {
		return time.Time{}, apperrors.NewValidationError("payment.payload", "authorization expiry is not a unix time")
	}
	margin := time.Duration(runtime_common_settings.SettlementMarginSeconds) * time.Second
	return time.Unix(validBefore.Int64(), 0).Add(-margin), nil
}

func (s *X402PaymentReceiveSettlementStrategy) Settle(
	ctx context.Context,
	payment *payment_interfaces.PaymentReceivePayment,
) (json.RawMessage, error) {
	payload, requirements, baseUrl, err := s.decode(payment)
	if err != nil {
		return nil, err
	}
	settleResponse, err := s.x402FacilitatorRequester.Settle(ctx, baseUrl, payload, requirements)
	if err == nil && !settleResponse.Success {
		err = fmt.Errorf("facilitator refused the settlement: %s", settleResponse.ErrorReason)
	}
	if err != nil {
		s.paymentMetrics.RecordRejected(ctx, requirements.Network)
		return nil, apperrors.NewPaymentRequiredError(
			apperrors.SettlementFailedCode,
			"the payment could not be settled",
			err,
		)
	}
	s.paymentMetrics.RecordSettled(ctx, requirements.Network)

	receipt, err := json.Marshal(settleResponse)
	if err != nil {
		return nil, apperrors.NewInternalError("payment_receipt_encoding_failed", err)
	}
	return receipt, nil
}

func (s *X402PaymentReceiveSettlementStrategy) decode(
	payment *payment_interfaces.PaymentReceivePayment,
) (*x402.PaymentPayload, *x402.PaymentRequirements, string, error) {
	payload := &x402.PaymentPayload{}
	if err := json.Unmarshal(payment.Payload, payload); err != nil {
		return nil, nil, "", apperrors.NewValidationError("payment.payload", "must be an x402 payment payload")
	}
	requirements := &x402.PaymentRequirements{}
	if err := json.Unmarshal(payment.Requirements, requirements); err != nil {
		return nil, nil, "", apperrors.NewValidationError(
			"payment.requirements",
			"must be x402 payment requirements",
		)
	}
	baseUrl, configured := s.paymentReceiveSettings.Facilitators.BaseUrlFor(requirements.Network)
	if !configured {
		return nil, nil, "", apperrors.NewUnavailableError(
			apperrors.FacilitatorUnavailableCode,
			"the payment facilitator is unavailable",
			errors.New("no facilitator configured for network "+requirements.Network),
		)
	}
	return payload, requirements, baseUrl, nil
}
