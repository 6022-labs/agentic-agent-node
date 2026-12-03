package requests

import (
	"strconv"
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/ethereum/go-ethereum/common"
)

// GetPaymentTokenRequest names an ERC-20 by CAIP-2 network and address.
type GetPaymentTokenRequest struct {
	Network string `query:"network" form:"network" json:"network" binding:"required"`
	Asset   string `query:"asset"   form:"asset"   json:"asset"   binding:"required"`

	chainId uint64
}

func (r *GetPaymentTokenRequest) ValidateAndSanitize() error {
	chainId, err := helpers.ParseCaip2(r.Network)
	if err != nil {
		return errors.NewValidationError("network", err.Error())
	}
	r.chainId = chainId
	r.Network = helpers.FormatCaip2(chainId)

	asset := strings.TrimSpace(r.Asset)
	if !common.IsHexAddress(asset) {
		return errors.NewValidationError("asset", "must be a hex address")
	}
	r.Asset = strings.ToLower(asset)
	return nil
}

// ChainId is the network's plain chain id, set by ValidateAndSanitize.
func (r *GetPaymentTokenRequest) ChainId() string {
	return strconv.FormatUint(r.chainId, 10)
}
