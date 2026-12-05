package services_test

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/services"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	runtime_common_settings "github.com/6022-labs/agentic-agent-node/src/runtime_common/settings"
	metrics_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_payment_mocks/metrics_mocks/interfaces_mocks"
	payment_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_payment_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
)

const (
	settlementTestNetwork     = "eip155:80002"
	settlementTestFacilitator = "https://facilitator.test"
)

func newX402SettlementStrategy(
	mockX402FacilitatorRequester *payment_interfaces_mocks.MockX402FacilitatorRequesterInterface,
	mockPaymentMetrics *metrics_interfaces_mocks.MockPaymentMetricsInterface,
) *services.X402PaymentReceiveSettlementStrategy {
	return services.NewX402PaymentReceiveSettlementStrategy(
		mockX402FacilitatorRequester,
		mockPaymentMetrics,
		&runtime_common_settings.PaymentReceiveSettings{
			Facilitators: runtime_common_settings.PaymentFacilitatorsSettings{
				settlementTestNetwork: runtime_common_settings.PaymentFacilitator{
					BaseUrl:           settlementTestFacilitator,
					MaxTimeoutSeconds: 90,
				},
			},
		},
	)
}

func x402SettlementTestPayment(
	t *testing.T,
	network string,
	validBefore time.Time,
) *payment_interfaces.PaymentReceivePayment {
	t.Helper()
	requirements := &x402.PaymentRequirements{
		Scheme:  x402.SchemeExact,
		Network: network,
		Amount:  "10000",
		Asset:   common_tests.RandomEthAddress().Hex(),
		PayTo:   common_tests.RandomEthAddress().Hex(),
	}
	payload := &x402.PaymentPayload{
		X402Version: x402.Version,
		Accepted:    requirements,
		Payload: x402.ExactEvmPayload{
			Signature: "0xsignature",
			Eip3009Authorization: &x402.Eip3009Authorization{
				From:        common_tests.RandomEthAddress().Hex(),
				To:          requirements.PayTo,
				Value:       "10000",
				ValidAfter:  "0",
				ValidBefore: strconv.FormatInt(validBefore.Unix(), 10),
				Nonce:       "0x01",
			},
		},
	}
	encodedPayload, err := json.Marshal(payload)
	assert.NoError(t, err)
	encodedRequirements, err := json.Marshal(requirements)
	assert.NoError(t, err)
	return &payment_interfaces.PaymentReceivePayment{
		Method:       enums.PaymentMethodX402,
		Payload:      encodedPayload,
		Requirements: encodedRequirements,
	}
}
