package responses

import "github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"

// PaymentTokenResponse is what an ERC-20 says about itself, read through the node's RPC.
type PaymentTokenResponse struct {
	Name                string                    `json:"name"`
	Symbol              string                    `json:"symbol"`
	Decimals            uint8                     `json:"decimals"`
	AssetTransferMethod enums.AssetTransferMethod `json:"assetTransferMethod" enums:"eip3009,permit2"`
}
