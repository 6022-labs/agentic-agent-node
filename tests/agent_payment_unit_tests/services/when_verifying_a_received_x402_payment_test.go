package services_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/services"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	metrics_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_payment_mocks/metrics_mocks/interfaces_mocks"
	payment_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_payment_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenVerifyingAReceivedX402PaymentTestingSuite struct {
	sut *services.X402PaymentReceiveSettlementStrategy

	mockX402FacilitatorRequester *payment_interfaces_mocks.MockX402FacilitatorRequesterInterface
	mockPaymentMetrics           *metrics_interfaces_mocks.MockPaymentMetricsInterface
}

func WhenVerifyingAReceivedX402PaymentBeforeEach(t *testing.T) *WhenVerifyingAReceivedX402PaymentTestingSuite {
	mockController := gomock.NewController(t)

	mockX402FacilitatorRequester := payment_interfaces_mocks.NewMockX402FacilitatorRequesterInterface(mockController)
	mockPaymentMetrics := metrics_interfaces_mocks.NewMockPaymentMetricsInterface(mockController)

	return &WhenVerifyingAReceivedX402PaymentTestingSuite{
		sut:                          newX402SettlementStrategy(mockX402FacilitatorRequester, mockPaymentMetrics),
		mockX402FacilitatorRequester: mockX402FacilitatorRequester,
		mockPaymentMetrics:           mockPaymentMetrics,
	}
}

func TestWhenVerifyingAReceivedX402Payment(t *testing.T) {
	t.Parallel()

	validBefore := time.Now().Add(5 * time.Minute)

	t.Run("Given a payload that is not an x402 payment payload", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a ValidationError on payment.payload", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAReceivedX402PaymentBeforeEach(t)
			payment := x402SettlementTestPayment(t, settlementTestNetwork, validBefore)
			payment.Payload = json.RawMessage(`"not-a-payload"`)

			err := suite.sut.Verify(context.Background(), payment)

			var validationError *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "payment.payload", validationError.Field)
		})
	})

	t.Run("Given a payment on a network with no facilitator", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an UnavailableError facilitator_unavailable", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAReceivedX402PaymentBeforeEach(t)

			err := suite.sut.Verify(context.Background(), x402SettlementTestPayment(t, "eip155:1", validBefore))

			var unavailableError *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableError)
			assert.Equal(t, apperrors.FacilitatorUnavailableCode, unavailableError.Code)
		})
	})

	t.Run("Given the facilitator is unreachable", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenVerifyingAReceivedX402PaymentTestingSuite) {
			suite.mockX402FacilitatorRequester.EXPECT().
				Verify(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, assert.AnError)
		}

		t.Run("Should return an UnavailableError facilitator_unavailable", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAReceivedX402PaymentBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Verify(
				context.Background(),
				x402SettlementTestPayment(t, settlementTestNetwork, validBefore),
			)

			var unavailableError *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableError)
			assert.Equal(t, apperrors.FacilitatorUnavailableCode, unavailableError.Code)
		})
	})

	t.Run("Given the facilitator refuses the payment", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenVerifyingAReceivedX402PaymentTestingSuite) {
			suite.mockX402FacilitatorRequester.EXPECT().
				Verify(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&x402.VerifyResponse{IsValid: false, InvalidReason: "insufficient_funds"}, nil)
			suite.mockPaymentMetrics.EXPECT().RecordRejected(gomock.Any(), settlementTestNetwork).Times(1)
		}

		t.Run("Should return a PaymentRequiredError with the facilitator's reason", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAReceivedX402PaymentBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Verify(
				context.Background(),
				x402SettlementTestPayment(t, settlementTestNetwork, validBefore),
			)

			var paymentRequiredError *apperrors.PaymentRequiredError
			assert.ErrorAs(t, err, &paymentRequiredError)
			assert.Equal(t, "insufficient_funds", paymentRequiredError.Code)
		})

		// The RecordRejected expectation in initSuite is the assertion.
		t.Run("Should record a rejection on the payment's network", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAReceivedX402PaymentBeforeEach(t)
			initSuite(suite)

			_ = suite.sut.Verify(context.Background(), x402SettlementTestPayment(t, settlementTestNetwork, validBefore))
		})
	})

	t.Run("Given the facilitator refuses the payment without a reason", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenVerifyingAReceivedX402PaymentTestingSuite) {
			suite.mockX402FacilitatorRequester.EXPECT().
				Verify(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&x402.VerifyResponse{IsValid: false}, nil)
			suite.mockPaymentMetrics.EXPECT().RecordRejected(gomock.Any(), gomock.Any())
		}

		t.Run("Should return a PaymentRequiredError invalid_payment", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAReceivedX402PaymentBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Verify(
				context.Background(),
				x402SettlementTestPayment(t, settlementTestNetwork, validBefore),
			)

			var paymentRequiredError *apperrors.PaymentRequiredError
			assert.ErrorAs(t, err, &paymentRequiredError)
			assert.Equal(t, "invalid_payment", paymentRequiredError.Code)
		})
	})

	t.Run("Given the facilitator validates the payment", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenVerifyingAReceivedX402PaymentTestingSuite) {
			suite.mockPaymentMetrics.EXPECT().RecordVerified(gomock.Any(), settlementTestNetwork).Times(1)
		}

		// The Verify expectation is the assertion.
		t.Run("Should ask the network's facilitator with the signed payload and its requirements", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAReceivedX402PaymentBeforeEach(t)
			initSuite(suite)
			payment := x402SettlementTestPayment(t, settlementTestNetwork, validBefore)
			suite.mockX402FacilitatorRequester.EXPECT().
				Verify(
					gomock.Any(),
					settlementTestFacilitator,
					gomock.Cond(func(payload *x402.PaymentPayload) bool {
						return payload.Payload.Eip3009Authorization != nil && payload.Payload.Signature == "0xsignature"
					}),
					gomock.Cond(func(requirements *x402.PaymentRequirements) bool {
						return requirements.Network == settlementTestNetwork && requirements.Amount == "10000"
					}),
				).
				Return(&x402.VerifyResponse{IsValid: true}, nil).
				Times(1)

			err := suite.sut.Verify(context.Background(), payment)

			assert.NoError(t, err)
		})

		// The RecordVerified expectation in initSuite is the assertion.
		t.Run("Should record the verification on the payment's network", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAReceivedX402PaymentBeforeEach(t)
			initSuite(suite)
			suite.mockX402FacilitatorRequester.EXPECT().
				Verify(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&x402.VerifyResponse{IsValid: true}, nil)

			err := suite.sut.Verify(
				context.Background(),
				x402SettlementTestPayment(t, settlementTestNetwork, validBefore),
			)

			assert.NoError(t, err)
		})
	})
}
