package services

import (
	"context"
	"fmt"

	identity_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_identity/services/interfaces"
	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

// Eip191Signer answers sign-in challenges (EIP-4361) with the node wallet.
type Eip191Signer struct {
	*AbstractWalletSigner
}

func NewEip191Signer(
	agentResolver identity_interfaces.AgentResolverInterface,
	walletCredentialsStorage identity_interfaces.WalletCredentialsStorageInterface,
) *Eip191Signer {
	return &Eip191Signer{
		AbstractWalletSigner: NewAbstractWalletSigner(agentResolver, walletCredentialsStorage),
	}
}

func (s *Eip191Signer) SignMessage(ctx context.Context, message string) (string, error) {
	key, err := s.load(ctx)
	if err != nil {
		return "", err
	}

	signature, err := crypto.Sign(accounts.TextHash([]byte(message)), key)
	if err != nil {
		return "", fmt.Errorf("sign eip191 message: %w", err)
	}
	signature[crypto.RecoveryIDOffset] += 27
	return hexutil.Encode(signature), nil
}

func (s *Eip191Signer) WalletAddress(ctx context.Context) (common.Address, error) {
	key, err := s.load(ctx)
	if err != nil {
		return common.Address{}, err
	}
	return crypto.PubkeyToAddress(key.PublicKey), nil
}
