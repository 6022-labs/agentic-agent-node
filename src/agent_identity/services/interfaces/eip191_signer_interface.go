package interfaces

import (
	"context"

	"github.com/ethereum/go-ethereum/common"
)

// Eip191SignerInterface signs EIP-191 version 0x45 (personal_sign) messages with the node's EVM wallet key.
type Eip191SignerInterface interface {
	// SignMessage signs the prefixed message hash, returning 0x hex with v as 27/28.
	SignMessage(ctx context.Context, message string) (string, error)
	// WalletAddress returns the address the signatures recover to.
	WalletAddress(ctx context.Context) (common.Address, error)
}
