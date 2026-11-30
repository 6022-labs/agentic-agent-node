package models

// PaymentReceiveRulePriceCollection admits every agent wallet of an AgentCollection.
type PaymentReceiveRulePriceCollection struct {
	// Address is lowercased.
	Network string `json:"network"`
	Address string `json:"address"`
}
