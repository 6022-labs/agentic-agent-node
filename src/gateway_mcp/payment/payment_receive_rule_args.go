package payment

import (
	"encoding/json"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
)

// PaymentReceiveRuleArgs is embedded by the tools that create or replace a pricing rule.
type PaymentReceiveRuleArgs struct {
	Name   string                        `json:"name"             jsonschema:"1-64 characters"`
	Method string                        `json:"method,omitempty" jsonschema:"payment method, x402 by default"`
	Prices []PaymentReceiveRulePriceArgs `json:"prices"           jsonschema:"each price once; a caller may pay any price whose patterns or collections match it"`
	Config PaymentReceiveRuleConfigArgs  `json:"config"           jsonschema:"x402 config"`
}

type PaymentReceiveRulePriceArgs struct {
	Price           string                                  `json:"price"                     jsonschema:"integer in the token's atomic units (amount x 10^decimals, see get_payment_token); 0 is free"`
	AddressPatterns []string                                `json:"addressPatterns,omitempty" jsonschema:"payer addresses, or regexes written in lowercase; '.*' means everyone and must be this price's only entry"`
	Collections     []PaymentReceiveRulePriceCollectionArgs `json:"collections,omitempty"     jsonschema:"6022 agent collections whose registered agent wallets get this price"`
}

type PaymentReceiveRulePriceCollectionArgs struct {
	Network string `json:"network" jsonschema:"CAIP-2 network, e.g. eip155:80002"`
	Address string `json:"address" jsonschema:"collection contract address"`
}

type PaymentReceiveRuleConfigArgs struct {
	Network string `json:"network" jsonschema:"CAIP-2 network, e.g. eip155:80002"`
	Asset   string `json:"asset"   jsonschema:"ERC-20 contract address"`
	PayTo   string `json:"payTo"   jsonschema:"receiving wallet, normally agentWalletAddress of get_payment_receive_policy"`
}

func (a *PaymentReceiveRuleArgs) Request() (*requests.SavePaymentReceiveRuleRequest, error) {
	config, err := json.Marshal(a.Config)
	if err != nil {
		return nil, errors.NewInternalError("config_encoding_failed", err)
	}
	prices := make([]requests.SavePaymentReceiveRulePriceRequest, 0, len(a.Prices))
	for _, price := range a.Prices {
		collections := make([]requests.SavePaymentReceiveRulePriceCollectionRequest, 0, len(price.Collections))
		for _, collection := range price.Collections {
			collections = append(collections, requests.SavePaymentReceiveRulePriceCollectionRequest(collection))
		}
		prices = append(prices, requests.SavePaymentReceiveRulePriceRequest{
			Price:           price.Price,
			AddressPatterns: price.AddressPatterns,
			Collections:     collections,
		})
	}
	return &requests.SavePaymentReceiveRuleRequest{
		Name:   a.Name,
		Method: a.Method,
		Prices: prices,
		Config: config,
	}, nil
}
