package requests

import (
	"encoding/json"

	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
)

// SavePaymentReceiveRuleRequest is one token's pricing rule, forwarded as-is; the runtime validates it.
type SavePaymentReceiveRuleRequest struct {
	Name   string                               `json:"name"`
	Method string                               `json:"method,omitempty"`
	Prices []SavePaymentReceiveRulePriceRequest `json:"prices"`
	Config json.RawMessage                      `json:"config"           swaggertype:"object"`
}

// SavePaymentReceiveRulePriceRequest is one price of a rule and the payers it applies to.
type SavePaymentReceiveRulePriceRequest struct {
	Price           string                                         `json:"price"`
	AddressPatterns []string                                       `json:"addressPatterns"`
	Collections     []SavePaymentReceiveRulePriceCollectionRequest `json:"collections"`
}

// SavePaymentReceiveRulePriceCollectionRequest names a price's AgentCollection.
type SavePaymentReceiveRulePriceCollectionRequest struct {
	Network string `json:"network"`
	Address string `json:"address"`
}

// ToExternalPaymentReceiveRule maps the request onto the runtime's payment-receive-rule payload.
func (r *SavePaymentReceiveRuleRequest) ToExternalPaymentReceiveRule() *models.ExternalPaymentReceiveRule {
	prices := make([]models.ExternalPaymentReceiveRulePrice, 0, len(r.Prices))
	for _, price := range r.Prices {
		prices = append(prices, models.ExternalPaymentReceiveRulePrice{
			Price:           price.Price,
			AddressPatterns: price.AddressPatterns,
			Collections:     r.toExternalCollections(price.Collections),
		})
	}
	return &models.ExternalPaymentReceiveRule{
		Name:   r.Name,
		Method: r.Method,
		Prices: prices,
		Config: r.Config,
	}
}

func (r *SavePaymentReceiveRuleRequest) toExternalCollections(
	collections []SavePaymentReceiveRulePriceCollectionRequest,
) []models.ExternalPaymentReceiveRulePriceCollection {
	if collections == nil {
		return nil
	}
	external := make([]models.ExternalPaymentReceiveRulePriceCollection, 0, len(collections))
	for _, collection := range collections {
		external = append(external, models.ExternalPaymentReceiveRulePriceCollection{
			Network: collection.Network,
			Address: collection.Address,
		})
	}
	return external
}
