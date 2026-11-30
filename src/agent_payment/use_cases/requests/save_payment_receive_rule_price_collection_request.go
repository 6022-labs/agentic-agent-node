package requests

import (
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/ethereum/go-ethereum/common"
)

// SavePaymentReceiveRulePriceCollectionRequest names a price's AgentCollection.
type SavePaymentReceiveRulePriceCollectionRequest struct {
	Network string `json:"network"`
	Address string `json:"address"`
}

// ValidateAndSanitize canonicalizes the network and lowercases the address.
func (a *SavePaymentReceiveRulePriceCollectionRequest) ValidateAndSanitize(field string) error {
	chainId, err := helpers.ParseCaip2(a.Network)
	if err != nil {
		return errors.NewValidationError(field+".network", err.Error())
	}
	a.Network = helpers.FormatCaip2(chainId)

	address := strings.TrimSpace(a.Address)
	if !common.IsHexAddress(address) {
		return errors.NewValidationError(field+".address", "must be a hex address")
	}
	a.Address = strings.ToLower(address)
	return nil
}
