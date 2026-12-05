package interfaces

import "github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"

type PaymentReceiveSettlementStrategiesInterface interface {
	For(method enums.PaymentMethod) (PaymentReceiveSettlementStrategyInterface, bool)
}
