package services_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/services"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	metrics_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_payment_mocks/metrics_mocks/interfaces_mocks"
	payment_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_payment_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenComputingAReceivedX402PaymentSettleByTestingSuite struct {
	sut *services.X402PaymentReceiveSettlementStrategy
}

func WhenComputingAReceivedX402PaymentSettleByBeforeEach(
	t *testing.T,
) *WhenComputingAReceivedX402PaymentSettleByTestingSuite {
	mockController := gomock.NewController(t)

	return &WhenComputingAReceivedX402PaymentSettleByTestingSuite{
		sut: newX402SettlementStrategy(
			payment_interfaces_mocks.NewMockX402FacilitatorRequesterInterface(mockController),
			metrics_interfaces_mocks.NewMockPaymentMetricsInterface(mockController),
		),
	}
}

func TestWhenComputingAReceivedX402PaymentSettleBy(t *testing.T) {
	t.Parallel()

	validBefore := time.Now().Add(5 * time.Minute).Truncate(time.Second)

	t.Run("Given a payload that is not an x402 payment payload", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a ValidationError on payment.payload", func(t *testing.T) {
			t.Parallel()

			suite := WhenComputingAReceivedX402PaymentSettleByBeforeEach(t)
			payment := x402SettlementTestPayment(t, settlementTestNetwork, validBefore)
			payment.Payload = json.RawMessage(`[]`)

			_, err := suite.sut.SettleBy(payment)

			var validationError *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "payment.payload", validationError.Field)
		})
	})

	t.Run("Given an authorization whose expiry is not a unix time", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a ValidationError on payment.payload", func(t *testing.T) {
			t.Parallel()

			suite := WhenComputingAReceivedX402PaymentSettleByBeforeEach(t)
			payment := x402SettlementTestPayment(t, settlementTestNetwork, validBefore)
			payment.Payload = json.RawMessage(`{"payload":{"authorization":{"validBefore":"soon"}}}`)

			_, err := suite.sut.SettleBy(payment)

			var validationError *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "payment.payload", validationError.Field)
		})
	})

	t.Run("Given a valid x402 payment", func(t *testing.T) {
		t.Parallel()

		t.Run("Should leave the settlement margin before the authorization expires", func(t *testing.T) {
			t.Parallel()

			suite := WhenComputingAReceivedX402PaymentSettleByBeforeEach(t)

			settleBy, err := suite.sut.SettleBy(x402SettlementTestPayment(t, settlementTestNetwork, validBefore))

			assert.NoError(t, err)
			assert.Equal(t, validBefore.Add(-90*time.Second), settleBy)
		})
	})
}
