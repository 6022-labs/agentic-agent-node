package payment

import (
	"encoding/json"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
)

// PaymentSpendRuleArgs is embedded by the tools that create or replace a spend rule.
type PaymentSpendRuleArgs struct {
	Name                string                       `json:"name"                          jsonschema:"1-64 characters"`
	Method              string                       `json:"method,omitempty"              jsonschema:"payment method, x402 by default"`
	MaxAmountPerPayment *string                      `json:"maxAmountPerPayment,omitempty" jsonschema:"cap on one payment, in the token's atomic units; a rule needs a cap, a window, or both"`
	Windows             []PaymentSpendRuleWindowArgs `json:"windows,omitempty"             jsonschema:"recurring budgets, each windowSeconds once"`
	Config              PaymentSpendRuleConfigArgs   `json:"config"                        jsonschema:"x402 config"`
}

type PaymentSpendRuleWindowArgs struct {
	WindowSeconds int    `json:"windowSeconds" jsonschema:"period in seconds, e.g. 86400 for a day"`
	MaxAmount     string `json:"maxAmount"     jsonschema:"budget per period, in the token's atomic units"`
}

type PaymentSpendRuleConfigArgs struct {
	Network             string `json:"network"                       jsonschema:"CAIP-2 network, e.g. eip155:80002"`
	Asset               string `json:"asset"                         jsonschema:"ERC-20 contract address"`
	AssetTransferMethod string `json:"assetTransferMethod,omitempty" jsonschema:"eip3009 or permit2; unset accepts any"`
}

func (a *PaymentSpendRuleArgs) Request() (*requests.SavePaymentSpendRuleRequest, error) {
	config, err := json.Marshal(a.Config)
	if err != nil {
		return nil, errors.NewInternalError("config_encoding_failed", err)
	}
	windows := make([]requests.SavePaymentSpendRuleWindowRequest, 0, len(a.Windows))
	for _, window := range a.Windows {
		windows = append(windows, requests.SavePaymentSpendRuleWindowRequest(window))
	}
	return &requests.SavePaymentSpendRuleRequest{
		Name:                a.Name,
		MaxAmountPerPayment: a.MaxAmountPerPayment,
		Windows:             windows,
		Method:              a.Method,
		Config:              config,
	}, nil
}
