package requests

import (
	"fmt"
	"strings"

	payment_helpers "github.com/6022-labs/agentic-agent-node/src/agent_payment/helpers"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/holiman/uint256"
	"github.com/samber/lo"
)

// maxPriceCollections bounds on-chain reads per price.
const maxPriceCollections = 20

// SavePaymentReceiveRulePriceRequest is one price of a rule and the payers it applies to.
type SavePaymentReceiveRulePriceRequest struct {
	Price           string                                         `json:"price"`
	AddressPatterns []string                                       `json:"addressPatterns"`
	Collections     []SavePaymentReceiveRulePriceCollectionRequest `json:"collections"`
}

// ValidateAndSanitize canonicalizes the row; index names it in error fields.
func (a *SavePaymentReceiveRulePriceRequest) ValidateAndSanitize(index int) error {
	priceField := fmt.Sprintf("prices[%d].price", index)
	patternsField := fmt.Sprintf("prices[%d].addressPatterns", index)
	collectionsField := fmt.Sprintf("prices[%d].collections", index)

	price, err := uint256.FromDecimal(strings.TrimSpace(a.Price))
	if err != nil {
		return errors.NewValidationError(
			priceField,
			"must be a non-negative integer in the asset's atomic units (0 = free)",
		)
	}
	// Canonical so "01" and "1" cannot be two rows of one price.
	a.Price = price.Dec()

	if len(a.AddressPatterns) == 0 && len(a.Collections) == 0 {
		return errors.NewValidationError(
			patternsField,
			"at least one pattern or collection is required (\".*\" opens it to everyone)",
		)
	}
	patterns, err := payment_helpers.SanitizeAddressPatterns(patternsField, a.AddressPatterns)
	if err != nil {
		return err
	}
	a.AddressPatterns = patterns
	if a.IsOpenToAnyone() && len(a.Collections) > 0 {
		return errors.NewValidationError(
			collectionsField,
			"\".*\" already covers everyone; remove the collections",
		)
	}
	return a.sanitizeCollections(collectionsField)
}

// IsOpenToAnyone reports whether the price applies to every caller.
func (a *SavePaymentReceiveRulePriceRequest) IsOpenToAnyone() bool {
	return lo.Contains(a.AddressPatterns, payment_helpers.EveryonePattern)
}

func (a *SavePaymentReceiveRulePriceRequest) sanitizeCollections(field string) error {
	if len(a.Collections) > maxPriceCollections {
		return errors.NewValidationError(field, fmt.Sprintf("at most %d collections", maxPriceCollections))
	}
	collections := make([]SavePaymentReceiveRulePriceCollectionRequest, 0, len(a.Collections))
	seen := make(map[SavePaymentReceiveRulePriceCollectionRequest]bool, len(a.Collections))
	for i := range a.Collections {
		if err := a.Collections[i].ValidateAndSanitize(fmt.Sprintf("%s[%d]", field, i)); err != nil {
			return err
		}
		if seen[a.Collections[i]] {
			continue
		}
		seen[a.Collections[i]] = true
		collections = append(collections, a.Collections[i])
	}
	a.Collections = collections
	return nil
}
