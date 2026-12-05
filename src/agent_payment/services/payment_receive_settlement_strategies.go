package services

import (
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	"go.uber.org/dig"
)

type PaymentReceiveSettlementStrategies struct {
	byMethod map[enums.PaymentMethod]payment_interfaces.PaymentReceiveSettlementStrategyInterface
}

type NewPaymentReceiveSettlementStrategiesParams struct {
	dig.In

	Strategies []payment_interfaces.PaymentReceiveSettlementStrategyInterface `group:"payment_receive_settlement_strategies"`
}

func NewPaymentReceiveSettlementStrategies(
	params NewPaymentReceiveSettlementStrategiesParams,
) *PaymentReceiveSettlementStrategies {
	byMethod := map[enums.PaymentMethod]payment_interfaces.PaymentReceiveSettlementStrategyInterface{}
	for _, strategy := range params.Strategies {
		byMethod[strategy.Method()] = strategy
	}
	return &PaymentReceiveSettlementStrategies{byMethod: byMethod}
}

func (r *PaymentReceiveSettlementStrategies) For(
	method enums.PaymentMethod,
) (payment_interfaces.PaymentReceiveSettlementStrategyInterface, bool) {
	strategy, ok := r.byMethod[method]
	return strategy, ok
}
