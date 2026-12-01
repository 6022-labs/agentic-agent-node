package services

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
	core_settings "github.com/6022-labs/agentic-agent-node/src/gateway/core/settings"
	identity_settings "github.com/6022-labs/agentic-agent-node/src/gateway/identity/settings"
)

// SignInWithXChallenger issues stateless challenges; SignInWithXVerifier recognizes them by their nonce MAC.
type SignInWithXChallenger struct {
	*AbstractSignInWithXService
	blockchainConfigClient interfaces.BlockchainConfigClientInterface
}

func NewSignInWithXChallenger(
	jwtSettings *core_settings.JwtSettings,
	gatewaySettings *core_settings.GatewaySettings,
	agentIdentitySettings *identity_settings.AgentIdentitySettings,
	signInWithXSettings *core_settings.SignInWithXSettings,
	blockchainConfigClient interfaces.BlockchainConfigClientInterface,
) *SignInWithXChallenger {
	return &SignInWithXChallenger{
		AbstractSignInWithXService: NewAbstractSignInWithXService(
			jwtSettings,
			gatewaySettings,
			agentIdentitySettings,
			signInWithXSettings,
		),
		blockchainConfigClient: blockchainConfigClient,
	}
}

func (c *SignInWithXChallenger) Challenge(ctx context.Context, routePath string) (*x402.SignInWithXChallenge, error) {
	chains, err := c.supportedChains(ctx)
	if err != nil {
		return nil, err
	}
	if len(chains) == 0 {
		return nil, nil
	}
	issuedAt := time.Now().UTC().Truncate(time.Second)
	info := x402.SignInWithXInfo{
		Domain:         c.domain(),
		Uri:            c.uri(routePath),
		Version:        x402.SignInWithXVersion,
		IssuedAt:       issuedAt.Format(time.RFC3339),
		ExpirationTime: issuedAt.Add(c.signInWithXSettings.ChallengeTtl()).Format(time.RFC3339),
		Statement:      c.signInWithXSettings.Statement,
	}
	if err := c.seal(&info); err != nil {
		return nil, err
	}
	return &x402.SignInWithXChallenge{Info: info, SupportedChains: chains}, nil
}

// supportedChains offers every configured EVM chain as CAIP-2, sorted so the challenge reads the same each time.
func (c *SignInWithXChallenger) supportedChains(ctx context.Context) ([]x402.SignInWithXChain, error) {
	config, err := c.blockchainConfigClient.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to read the configured chains: %w", err)
	}
	networks := make([]string, 0, len(config.EvmChains))
	for chainId := range config.EvmChains {
		networks = append(networks, helpers.Caip2Eip155Prefix+chainId)
	}
	slices.Sort(networks)
	chains := make([]x402.SignInWithXChain, 0, len(networks))
	for _, network := range networks {
		chains = append(chains, x402.SignInWithXChain{ChainId: network, Type: x402.SignInWithXTypeEip191})
	}
	return chains, nil
}
