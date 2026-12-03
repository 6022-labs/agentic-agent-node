package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
)

// Erc20Token is what an ERC-20 told about itself and how x402 can move it.
type Erc20Token struct {
	// Name is "" when the token's name() reverts: it is optional in ERC-20.
	Name                string
	Symbol              string
	Decimals            uint8
	AssetTransferMethod enums.AssetTransferMethod
	// Eip712Name and Eip712Version are set only for eip3009.
	Eip712Name    string
	Eip712Version string
}

// Erc20RequesterInterface reads an ERC-20 through the chain RPC: its metadata and how x402 can move it.
type Erc20RequesterInterface interface {
	// TokenOf errors when no ERC-20 answers at asset, or with UnavailableError when the RPC fails mid-detection.
	// The token is eip3009 + domain name/version for an EIP-3009 token with a usable EIP-712 domain, else permit2.
	TokenOf(ctx context.Context, chainId string, asset string) (*Erc20Token, error)
}
