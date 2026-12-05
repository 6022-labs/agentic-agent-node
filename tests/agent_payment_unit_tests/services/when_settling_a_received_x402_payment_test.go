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

type WhenSettlingAReceivedX402PaymentTestingSuite struct {
	sut *services.X402PaymentReceiveSettlementStrategy

	mockX402FacilitatorRequester *payment_interfaces_mocks.MockX402FacilitatorRequesterInterface
	mockPaymentMetrics           *metrics_interfaces_mocks.MockPaymentMetricsInterface
}

func WhenSettlingAReceivedX402PaymentBeforeEach(t *testing.T) *WhenSettlingAReceivedX402PaymentTestingSuite {
	mockController := gomock.NewController(t)

	mockX402FacilitatorRequester := payment_interfaces_mocks.NewMockX402FacilitatorRequesterInterface(mockController)
	mockPaymentMetrics := metrics_interfaces_mocks.NewMockPaymentMetricsInterface(mockController)

	return &WhenSettlingAReceivedX402PaymentTestingSuite{
		sut:                          newX402SettlementStrategy(mockX402FacilitatorRequester, mockPaymentMetrics),
		mockX402FacilitatorRequester: mockX402FacilitatorRequester,
		mockPaymentMetrics:           mockPaymentMetrics,
	}
}

func TestWhenSettlingAReceivedX402Payment(t *testing.T) {
	t.Parallel()

	validBefore := time.Now().Add(5 * time.Minute)

	t.Run("Given the facilitator is unreachable", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSettlingAReceivedX402PaymentTestingSuite) {
			suite.mockX402FacilitatorRequester.EXPECT().
				Settle(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, assert.AnError)
			suite.mockPaymentMetrics.EXPECT().RecordRejected(gomock.Any(), settlementTestNetwork).Times(1)
		}

		t.Run("Should return a PaymentRequiredError settlement_failed", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettlingAReceivedX402PaymentBeforeEach(t)
			initSuite(suite)

			receipt, err := suite.sut.Settle(
				context.Background(),
				x402SettlementTestPayment(t, settlementTestNetwork, validBefore),
			)

			assert.Nil(t, receipt)
			var paymentRequiredError *apperrors.PaymentRequiredError
			assert.ErrorAs(t, err, &paymentRequiredError)
			assert.Equal(t, "settlement_failed", paymentRequiredError.Code)
		})

		// The RecordRejected expectation in initSuite is the assertion.
		t.Run("Should record a rejection on the payment's network", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettlingAReceivedX402PaymentBeforeEach(t)
			initSuite(suite)

			_, _ = suite.sut.Settle(
				context.Background(),
				x402SettlementTestPayment(t, settlementTestNetwork, validBefore),
			)
		})
	})

	t.Run("Given the facilitator refuses the settlement", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSettlingAReceivedX402PaymentTestingSuite) {
			suite.mockX402FacilitatorRequester.EXPECT().
				Settle(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&x402.SettleResponse{Success: false, ErrorReason: "insufficient_funds"}, nil)
			suite.mockPaymentMetrics.EXPECT().RecordRejected(gomock.Any(), settlementTestNetwork).Times(1)
		}

		t.Run("Should return a PaymentRequiredError settlement_failed", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettlingAReceivedX402PaymentBeforeEach(t)
			initSuite(suite)

			receipt, err := suite.sut.Settle(
				context.Background(),
				x402SettlementTestPayment(t, settlementTestNetwork, validBefore),
			)

			assert.Nil(t, receipt)
			var paymentRequiredError *apperrors.PaymentRequiredError
			assert.ErrorAs(t, err, &paymentRequiredError)
			assert.Equal(t, "settlement_failed", paymentRequiredError.Code)
		})

		// The RecordRejected expectation in initSuite is the assertion.
		t.Run("Should record a rejection on the payment's network", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettlingAReceivedX402PaymentBeforeEach(t)
			initSuite(suite)

			_, _ = suite.sut.Settle(
				context.Background(),
				x402SettlementTestPayment(t, settlementTestNetwork, validBefore),
			)
		})
	})

	t.Run("Given the facilitator settles the payment", func(t *testing.T) {
		t.Parallel()

		settleResponse := &x402.SettleResponse{
			Success:     true,
			Transaction: "0xtxhash",
			Network:     settlementTestNetwork,
		}

		initSuite := func(suite *WhenSettlingAReceivedX402PaymentTestingSuite) {
			suite.mockPaymentMetrics.EXPECT().RecordSettled(gomock.Any(), settlementTestNetwork).Times(1)
		}

		// The Settle expectation is the assertion.
		t.Run("Should settle with the network's facilitator", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettlingAReceivedX402PaymentBeforeEach(t)
			initSuite(suite)
			suite.mockX402FacilitatorRequester.EXPECT().
				Settle(
					gomock.Any(),
					settlementTestFacilitator,
					gomock.Cond(func(payload *x402.PaymentPayload) bool {
						return payload.Payload.Signature == "0xsignature"
					}),
					gomock.Cond(func(requirements *x402.PaymentRequirements) bool {
						return requirements.Network == settlementTestNetwork
					}),
				).
				Return(settleResponse, nil).
				Times(1)

			_, err := suite.sut.Settle(
				context.Background(),
				x402SettlementTestPayment(t, settlementTestNetwork, validBefore),
			)

			assert.NoError(t, err)
		})

		t.Run("Should return the facilitator's settle response as the receipt", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettlingAReceivedX402PaymentBeforeEach(t)
			initSuite(suite)
			suite.mockX402FacilitatorRequester.EXPECT().
				Settle(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(settleResponse, nil)

			receipt, err := suite.sut.Settle(
				context.Background(),
				x402SettlementTestPayment(t, settlementTestNetwork, validBefore),
			)

			assert.NoError(t, err)
			var decoded x402.SettleResponse
			assert.NoError(t, json.Unmarshal(receipt, &decoded))
			assert.Equal(t, *settleResponse, decoded)
		})
	})
}
