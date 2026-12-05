package services_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	payment_factory "github.com/6022-labs/agentic-agent-node/src/agent_payment_blockchain/factory"
	payment_services "github.com/6022-labs/agentic-agent-node/src/agent_payment_blockchain/services"
	"github.com/6022-labs/agentic-agent-node/src/runtime_common/settings"
	"github.com/6022-labs/agentic-agent-node/tests/agent_payment_blockchain_integration_tests/fixtures"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	runtime_metrics_mocks "github.com/6022-labs/agentic-agent-node/tests/runtime_common_mocks/metrics_mocks/interfaces_mocks"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenRequestingErc20TokenTestingSuite struct {
	anvilAccountSettings container_builders.AnvilAccountSettings
	client               *ethclient.Client
	sut                  *payment_services.Erc20Requester
}

func WhenRequestingErc20TokenBeforeEach(t *testing.T) *WhenRequestingErc20TokenTestingSuite {
	anvilAccountSettings := container_builders.GetAnvilContainerBuilder().Create()

	client, err := ethclient.Dial(anvilAccountSettings.HttpUrl)
	if err != nil {
		t.Fatalf("failed to dial anvil: %v", err)
	}
	t.Cleanup(client.Close)

	mockBlockchainRpcMetrics := runtime_metrics_mocks.NewMockBlockchainRpcMetricsInterface(gomock.NewController(t))
	mockBlockchainRpcMetrics.EXPECT().
		RecordRequest(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	return &WhenRequestingErc20TokenTestingSuite{
		anvilAccountSettings: anvilAccountSettings,
		client:               client,
		sut: payment_services.NewErc20Requester(
			payment_factory.NewEthClientFactory(
				evmChainsSettings(anvilAccountSettings),
				mockBlockchainRpcMetrics,
			),
		),
	}
}

func TestWhenRequestingErc20Token(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("Given an address with no contract code", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it", func(t *testing.T) {
			t.Parallel()
			suite := WhenRequestingErc20TokenBeforeEach(t)

			_, err := suite.sut.TokenOf(
				ctx,
				suite.anvilAccountSettings.ChainId,
				common.HexToAddress("0x000000000000000000000000000000000000dEaD").Hex(),
			)

			assert.ErrorContains(t, err, "no contract deployed at")
		})
	})

	t.Run("Given an address holding code that is not an ERC-20", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it", func(t *testing.T) {
			t.Parallel()
			suite := WhenRequestingErc20TokenBeforeEach(t)
			asset := container_builders.GetAnvilContainerBuilder().CreateContractlessAddress()

			_, err := suite.sut.TokenOf(ctx, suite.anvilAccountSettings.ChainId, asset.Hex())

			assert.ErrorContains(t, err, "no ERC-20 token answers")
		})
	})

	t.Run("Given an EIP-2612 token exposing an ERC-5267 EIP-712 domain but not EIP-3009", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept it as a permit2 asset with no domain", func(t *testing.T) {
			t.Parallel()
			suite := WhenRequestingErc20TokenBeforeEach(t)
			asset, err := fixtures.DeployErc20(
				ctx,
				suite.client,
				suite.anvilAccountSettings,
				fixtures.Erc20WithDomain,
				"Sixty Twenty Two",
				"6022",
			)
			assert.NoError(t, err)

			token, err := suite.sut.TokenOf(ctx, suite.anvilAccountSettings.ChainId, asset.Hex())

			assert.NoError(t, err)
			assert.Equal(t, enums.AssetTransferMethodPermit2, token.AssetTransferMethod)
			assert.Empty(t, token.Eip712Name)
			assert.Empty(t, token.Eip712Version)
		})
	})

	t.Run("Given a plain ERC-20 with no EIP-712 domain", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept it", func(t *testing.T) {
			t.Parallel()
			suite := WhenRequestingErc20TokenBeforeEach(t)
			asset, err := fixtures.DeployErc20(
				ctx,
				suite.client,
				suite.anvilAccountSettings,
				fixtures.Erc20WithoutDomain,
				"Plain Token",
				"PLAIN",
			)
			assert.NoError(t, err)

			_, err = suite.sut.TokenOf(ctx, suite.anvilAccountSettings.ChainId, asset.Hex())

			assert.NoError(t, err)
		})

		t.Run("Should route it through permit2", func(t *testing.T) {
			t.Parallel()
			suite := WhenRequestingErc20TokenBeforeEach(t)
			asset, err := fixtures.DeployErc20(
				ctx,
				suite.client,
				suite.anvilAccountSettings,
				fixtures.Erc20WithoutDomain,
				"Plain Token",
				"PLAIN",
			)
			assert.NoError(t, err)

			token, err := suite.sut.TokenOf(ctx, suite.anvilAccountSettings.ChainId, asset.Hex())

			assert.NoError(t, err)
			assert.Equal(t, enums.AssetTransferMethodPermit2, token.AssetTransferMethod)
		})

		t.Run("Should return the token's name, symbol and decimals", func(t *testing.T) {
			t.Parallel()
			suite := WhenRequestingErc20TokenBeforeEach(t)
			asset, err := fixtures.DeployErc20(
				ctx,
				suite.client,
				suite.anvilAccountSettings,
				fixtures.Erc20WithoutDomain,
				"Plain Token",
				"PLAIN",
			)
			assert.NoError(t, err)

			token, err := suite.sut.TokenOf(ctx, suite.anvilAccountSettings.ChainId, asset.Hex())

			assert.NoError(t, err)
			assert.Equal(t, "Plain Token", token.Name)
			assert.Equal(t, "PLAIN", token.Symbol)
			assert.Equal(t, uint8(18), token.Decimals)
		})

		t.Run("Should return no EIP-712 domain", func(t *testing.T) {
			t.Parallel()
			suite := WhenRequestingErc20TokenBeforeEach(t)
			asset, err := fixtures.DeployErc20(
				ctx,
				suite.client,
				suite.anvilAccountSettings,
				fixtures.Erc20WithoutDomain,
				"Plain Token",
				"PLAIN",
			)
			assert.NoError(t, err)

			token, err := suite.sut.TokenOf(ctx, suite.anvilAccountSettings.ChainId, asset.Hex())

			assert.NoError(t, err)
			assert.Empty(t, token.Eip712Name)
			assert.Empty(t, token.Eip712Version)
		})
	})
}

// evmChainsSettings points the eth client factory at the test's anvil chain.
func evmChainsSettings(anvilAccountSettings container_builders.AnvilAccountSettings) *settings.EvmChainsSettings {
	evmChains := settings.EvmChainsSettings{
		anvilAccountSettings.ChainId: {
			ChainId: anvilAccountSettings.ChainId,
			HttpUrl: anvilAccountSettings.HttpUrl,
		},
	}
	return &evmChains
}
