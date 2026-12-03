package requests

import (
	"encoding/json"
	"fmt"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

// maxRuleCollections bounds on-chain reads per save.
const maxRuleCollections = 50

// SavePaymentReceiveRuleRequest prices one token: Config names it, validated by the method's strategy.
type SavePaymentReceiveRuleRequest struct {
	SavePaymentRuleRequest
	Prices []SavePaymentReceiveRulePriceRequest `json:"prices"`
	Config json.RawMessage                      `json:"config" swaggertype:"object"`
}

func (a *SavePaymentReceiveRuleRequest) ValidateAndSanitize() error {
	if err := a.SavePaymentRuleRequest.ValidateAndSanitize(); err != nil {
		return err
	}

	if len(a.Prices) == 0 {
		return errors.NewValidationError("prices", "at least one price is required")
	}
	seen := make(map[string]bool, len(a.Prices))
	for i := range a.Prices {
		if err := a.Prices[i].ValidateAndSanitize(i); err != nil {
			return err
		}
		if seen[a.Prices[i].Price] {
			return errors.NewValidationError("prices", "each price may appear only once")
		}
		seen[a.Prices[i].Price] = true
	}
	if err := a.validateOpenPrices(); err != nil {
		return err
	}
	return a.validateCollectionCount()
}

// validateOpenPrices refuses open prices that would hide another price instead of applying it.
func (a *SavePaymentReceiveRuleRequest) validateOpenPrices() error {
	open := -1
	for j := range a.Prices {
		if !a.Prices[j].IsOpenToAnyone() {
			continue
		}
		if open >= 0 {
			return errors.NewValidationError(
				fmt.Sprintf("prices[%d].addressPatterns", j),
				"only one price can be open to anyone",
			)
		}
		open = j
	}
	if open >= 0 && a.Prices[open].Price == "0" && a.HasPaidPrice() {
		return errors.NewValidationError(
			fmt.Sprintf("prices[%d].price", open),
			"a free price for anyone leaves the paid prices uncollectable",
		)
	}
	return nil
}

func (a *SavePaymentReceiveRuleRequest) validateCollectionCount() error {
	distinct := map[SavePaymentReceiveRulePriceCollectionRequest]bool{}
	for i := range a.Prices {
		for _, collection := range a.Prices[i].Collections {
			distinct[collection] = true
		}
	}
	if len(distinct) > maxRuleCollections {
		return errors.NewValidationError(
			"prices",
			fmt.Sprintf("at most %d distinct collections across all prices", maxRuleCollections),
		)
	}
	return nil
}

// HasPaidPrice reports whether any price settles on-chain.
func (a *SavePaymentReceiveRuleRequest) HasPaidPrice() bool {
	for i := range a.Prices {
		if a.Prices[i].Price != "0" {
			return true
		}
	}
	return false
}
