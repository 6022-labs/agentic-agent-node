package services_test

import (
	"context"
	"encoding/hex"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/services"
	core_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/core_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenIssuingSignInWithXChallengeTestingSuite struct {
	sut *services.SignInWithXChallenger

	mockBlockchainConfigClient *core_mocks.MockBlockchainConfigClientInterface
}

func WhenIssuingSignInWithXChallengeBeforeEach(t *testing.T) *WhenIssuingSignInWithXChallengeTestingSuite {
	mockController := gomock.NewController(t)

	mockBlockchainConfigClient := core_mocks.NewMockBlockchainConfigClientInterface(mockController)

	return &WhenIssuingSignInWithXChallengeTestingSuite{
		sut: services.NewSignInWithXChallenger(
			siwxJwtSettings(),
			siwxGatewaySettings(),
			siwxAgentIdentitySettings(),
			siwxSignInWithXSettings(),
			mockBlockchainConfigClient,
		),
		mockBlockchainConfigClient: mockBlockchainConfigClient,
	}
}

func TestWhenIssuingSignInWithXChallenge(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("Given reading the configured chains fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenIssuingSignInWithXChallengeTestingSuite) {
			suite.mockBlockchainConfigClient.EXPECT().Get(ctx).Return(nil, assert.AnError)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenIssuingSignInWithXChallengeBeforeEach(t)
			initSuite(suite)

			challenge, err := suite.sut.Challenge(ctx, siwxRoutePath)

			assert.Nil(t, challenge)
			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given no configured chain", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenIssuingSignInWithXChallengeTestingSuite) {
			suite.mockBlockchainConfigClient.EXPECT().
				Get(ctx).
				Return(&models.ExternalBlockchainConfigPayload{EvmChains: map[string]models.ExternalEvmChainConfig{}}, nil)
		}

		t.Run("Should issue no challenge", func(t *testing.T) {
			t.Parallel()

			suite := WhenIssuingSignInWithXChallengeBeforeEach(t)
			initSuite(suite)

			challenge, err := suite.sut.Challenge(ctx, siwxRoutePath)

			assert.NoError(t, err)
			assert.Nil(t, challenge)
		})
	})

	t.Run("Given a gated route and configured chains", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenIssuingSignInWithXChallengeTestingSuite) {
			suite.mockBlockchainConfigClient.EXPECT().
				Get(ctx).
				Return(&models.ExternalBlockchainConfigPayload{EvmChains: map[string]models.ExternalEvmChainConfig{
					"8453":  {},
					"80002": {},
				}}, nil).
				AnyTimes()
		}

		t.Run("Should bind the challenge to the route's public URL", func(t *testing.T) {
			t.Parallel()

			suite := WhenIssuingSignInWithXChallengeBeforeEach(t)
			initSuite(suite)

			challenge, err := suite.sut.Challenge(ctx, siwxRoutePath)

			assert.NoError(t, err)
			assert.Equal(t, "agent.example.com", challenge.Info.Domain)
			assert.Equal(t, siwxUri, challenge.Info.Uri)
			assert.Equal(t, "1", challenge.Info.Version)
			assert.Equal(t, siwxStatement, challenge.Info.Statement)
		})

		t.Run("Should offer each chain as CAIP-2 for eip191 signing, sorted", func(t *testing.T) {
			t.Parallel()

			suite := WhenIssuingSignInWithXChallengeBeforeEach(t)
			initSuite(suite)

			challenge, err := suite.sut.Challenge(ctx, siwxRoutePath)

			assert.NoError(t, err)
			assert.Equal(t, []x402.SignInWithXChain{
				{ChainId: "eip155:80002", Type: x402.SignInWithXTypeEip191},
				{ChainId: "eip155:8453", Type: x402.SignInWithXTypeEip191},
			}, challenge.SupportedChains)
		})

		t.Run("Should issue a 32 hex character nonce", func(t *testing.T) {
			t.Parallel()

			suite := WhenIssuingSignInWithXChallengeBeforeEach(t)
			initSuite(suite)

			challenge, err := suite.sut.Challenge(ctx, siwxRoutePath)

			assert.NoError(t, err)
			assert.Len(t, challenge.Info.Nonce, 32)
			_, decodeErr := hex.DecodeString(challenge.Info.Nonce)
			assert.NoError(t, decodeErr)
		})

		t.Run("Should expire one ttl after it is issued", func(t *testing.T) {
			t.Parallel()

			suite := WhenIssuingSignInWithXChallengeBeforeEach(t)
			initSuite(suite)

			challenge, err := suite.sut.Challenge(ctx, siwxRoutePath)

			assert.NoError(t, err)
			issuedAt, err := time.Parse(time.RFC3339, challenge.Info.IssuedAt)
			assert.NoError(t, err)
			expiresAt, err := time.Parse(time.RFC3339, challenge.Info.ExpirationTime)
			assert.NoError(t, err)
			assert.WithinDuration(t, time.Now(), issuedAt, 2*time.Second)
			assert.Equal(t, 5*time.Minute, expiresAt.Sub(issuedAt))
		})

		t.Run("Should draw a fresh nonce for every challenge", func(t *testing.T) {
			t.Parallel()

			suite := WhenIssuingSignInWithXChallengeBeforeEach(t)
			initSuite(suite)

			first, err := suite.sut.Challenge(ctx, siwxRoutePath)
			assert.NoError(t, err)
			second, err := suite.sut.Challenge(ctx, siwxRoutePath)
			assert.NoError(t, err)

			assert.NotEqual(t, first.Info.Nonce, second.Info.Nonce)
		})
	})
}
