package services_test

import (
	"context"
	"math/big"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	payment_factory "github.com/6022-labs/agentic-agent-node/src/agent_payment_blockchain/factory"
	payment_services "github.com/6022-labs/agentic-agent-node/src/agent_payment_blockchain/services"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/runtime_common/settings"
	"github.com/6022-labs/agentic-agent-node/tests/agent_payment_blockchain_integration_tests/fixtures"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	runtime_metrics_mocks "github.com/6022-labs/agentic-agent-node/tests/runtime_common_mocks/metrics_mocks/interfaces_mocks"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

const (
	erc20TestAsset      = "0x41E94Eb019C0762f9Bfcf9Fb1E58725BfB0e7582"
	erc20TestChainId    = int64(80002)
	erc20TestChainIdStr = "80002"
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

// WhenRequestingErc20TokenFromAFakeRpcBeforeEach points the suite at a fake RPC for faults and tokens anvil lacks.
func WhenRequestingErc20TokenFromAFakeRpcBeforeEach(
	t *testing.T,
	methods map[string]erc20Method,
) *WhenRequestingErc20TokenTestingSuite {
	server := newErc20RpcServer(t, methods, true)
	t.Cleanup(server.Close)

	chains := settings.EvmChainsSettings{
		erc20TestChainIdStr: {ChainId: erc20TestChainIdStr, HttpUrl: server.URL},
	}

	mockBlockchainRpcMetrics := runtime_metrics_mocks.NewMockBlockchainRpcMetricsInterface(gomock.NewController(t))
	mockBlockchainRpcMetrics.EXPECT().
		RecordRequest(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	return &WhenRequestingErc20TokenTestingSuite{
		sut: payment_services.NewErc20Requester(payment_factory.NewEthClientFactory(&chains, mockBlockchainRpcMetrics)),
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

	t.Run("Given the token implements EIP-3009 and exposes eip712Domain", func(t *testing.T) {
		t.Parallel()

		methods := erc20ProbeMethods(t)
		methods["authorizationState"] = erc20Method{data: packErc20Output(t, "authorizationState", false)}
		methods["eip712Domain"] = erc20Method{data: packErc20Output(t, "eip712Domain",
			[1]byte{0x0f}, "USD Coin", "2", big.NewInt(erc20TestChainId),
			common.HexToAddress(erc20TestAsset), [32]byte{}, []*big.Int{})}

		t.Run("Should detect eip3009 and return the EIP-712 domain", func(t *testing.T) {
			t.Parallel()

			suite := WhenRequestingErc20TokenFromAFakeRpcBeforeEach(t, methods)

			token, err := suite.sut.TokenOf(
				context.Background(),
				erc20TestChainIdStr,
				erc20TestAsset,
			)

			assert.NoError(t, err)
			assert.Equal(t, enums.AssetTransferMethodEip3009, token.AssetTransferMethod)
			assert.Equal(t, "USD Coin", token.Eip712Name)
			assert.Equal(t, "2", token.Eip712Version)
		})
	})

	t.Run("Given an EIP-3009 token whose name/version match DOMAIN_SEPARATOR", func(t *testing.T) {
		t.Parallel()

		methods := erc20ProbeMethods(t)
		methods["authorizationState"] = erc20Method{data: packErc20Output(t, "authorizationState", false)}
		methods["name"] = erc20Method{data: packErc20Output(t, "name", "USD Coin")}
		methods["version"] = erc20Method{data: packErc20Output(t, "version", "2")}
		methods["DOMAIN_SEPARATOR"] = erc20Method{
			data: packErc20Output(t, "DOMAIN_SEPARATOR", eip712DomainSeparator(t, "USD Coin", "2")),
		}

		t.Run("Should detect eip3009 via the fallback", func(t *testing.T) {
			t.Parallel()

			suite := WhenRequestingErc20TokenFromAFakeRpcBeforeEach(t, methods)

			token, err := suite.sut.TokenOf(
				context.Background(),
				erc20TestChainIdStr,
				erc20TestAsset,
			)

			assert.NoError(t, err)
			assert.Equal(t, enums.AssetTransferMethodEip3009, token.AssetTransferMethod)
			assert.Equal(t, "USD Coin", token.Eip712Name)
			assert.Equal(t, "2", token.Eip712Version)
		})
	})

	t.Run("Given the token implements EIP-3009 but no eip712Domain and name() reverts", func(t *testing.T) {
		t.Parallel()

		methods := erc20ProbeMethods(t)
		methods["authorizationState"] = erc20Method{data: packErc20Output(t, "authorizationState", false)}
		methods["version"] = erc20Method{data: packErc20Output(t, "version", "2")}

		t.Run("Should fall back to permit2 with no domain", func(t *testing.T) {
			t.Parallel()

			suite := WhenRequestingErc20TokenFromAFakeRpcBeforeEach(t, methods)

			token, err := suite.sut.TokenOf(
				context.Background(),
				erc20TestChainIdStr,
				erc20TestAsset,
			)

			assert.NoError(t, err)
			assert.Equal(t, enums.AssetTransferMethodPermit2, token.AssetTransferMethod)
			assert.Empty(t, token.Eip712Name)
			assert.Empty(t, token.Eip712Version)
		})
	})

	t.Run("Given the token implements EIP-3009 but no eip712Domain and DOMAIN_SEPARATOR() reverts", func(t *testing.T) {
		t.Parallel()

		methods := erc20ProbeMethods(t)
		methods["authorizationState"] = erc20Method{data: packErc20Output(t, "authorizationState", false)}
		methods["name"] = erc20Method{data: packErc20Output(t, "name", "USD Coin")}
		methods["version"] = erc20Method{data: packErc20Output(t, "version", "2")}

		t.Run("Should fall back to permit2 with no domain", func(t *testing.T) {
			t.Parallel()

			suite := WhenRequestingErc20TokenFromAFakeRpcBeforeEach(t, methods)

			token, err := suite.sut.TokenOf(
				context.Background(),
				erc20TestChainIdStr,
				erc20TestAsset,
			)

			assert.NoError(t, err)
			assert.Equal(t, enums.AssetTransferMethodPermit2, token.AssetTransferMethod)
			assert.Empty(t, token.Eip712Name)
			assert.Empty(t, token.Eip712Version)
		})
	})

	t.Run("Given the token implements EIP-3009 but has no usable EIP-712 domain", func(t *testing.T) {
		t.Parallel()

		methods := erc20ProbeMethods(t)
		methods["authorizationState"] = erc20Method{data: packErc20Output(t, "authorizationState", false)}
		methods["name"] = erc20Method{data: packErc20Output(t, "name", "Some Token")}
		methods["version"] = erc20Method{data: packErc20Output(t, "version", "1")}
		methods["DOMAIN_SEPARATOR"] = erc20Method{data: packErc20Output(t, "DOMAIN_SEPARATOR", [32]byte{0x01})}

		t.Run("Should fall back to permit2 with no domain", func(t *testing.T) {
			t.Parallel()

			suite := WhenRequestingErc20TokenFromAFakeRpcBeforeEach(t, methods)

			token, err := suite.sut.TokenOf(
				context.Background(),
				erc20TestChainIdStr,
				erc20TestAsset,
			)

			assert.NoError(t, err)
			assert.Equal(t, enums.AssetTransferMethodPermit2, token.AssetTransferMethod)
			assert.Empty(t, token.Eip712Name)
			assert.Empty(t, token.Eip712Version)
		})
	})

	t.Run("Given the RPC fails while probing authorizationState", func(t *testing.T) {
		t.Parallel()

		methods := erc20ProbeMethods(t)
		methods["authorizationState"] = erc20Method{fault: true}

		t.Run("Should return an unavailable error instead of falling back to permit2", func(t *testing.T) {
			t.Parallel()

			suite := WhenRequestingErc20TokenFromAFakeRpcBeforeEach(t, methods)

			token, err := suite.sut.TokenOf(context.Background(), erc20TestChainIdStr, erc20TestAsset)

			assert.Nil(t, token)
			var unavailableErr *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &unavailableErr) {
				assert.Equal(t, "chain_rpc_unavailable", unavailableErr.Code)
			}
		})
	})

	t.Run("Given authorizationState fails with an execution error a node reports its own way", func(t *testing.T) {
		t.Parallel()

		executionErrors := map[string]rpcErrorAnswer{
			"Nethermind revert":   {code: -32015, message: "VM execution error."},
			"geth invalid opcode": {code: -32000, message: "invalid opcode: INVALID"},
			"geth out of gas":     {code: -32000, message: "out of gas"},
		}
		for node, answer := range executionErrors {
			t.Run("Should read "+node+" as no EIP-3009 and use permit2", func(t *testing.T) {
				t.Parallel()

				methods := erc20ProbeMethods(t)
				methods["authorizationState"] = erc20Method{rpcError: &answer}
				suite := WhenRequestingErc20TokenFromAFakeRpcBeforeEach(t, methods)

				token, err := suite.sut.TokenOf(context.Background(), erc20TestChainIdStr, erc20TestAsset)

				assert.NoError(t, err)
				assert.Equal(t, enums.AssetTransferMethodPermit2, token.AssetTransferMethod)
			})
		}
	})

	t.Run("Given authorizationState fails with a node fault", func(t *testing.T) {
		t.Parallel()

		nodeFaults := map[string]rpcErrorAnswer{
			"limit exceeded":   {code: -32005, message: "limit exceeded"},
			"internal error":   {code: -32603, message: "internal error"},
			"header not found": {code: -32000, message: "header not found"},
			"timeout":          {code: -32000, message: "execution aborted (timeout = 5s)"},
		}
		for fault, answer := range nodeFaults {
			t.Run("Should return an unavailable error on "+fault, func(t *testing.T) {
				t.Parallel()

				methods := erc20ProbeMethods(t)
				methods["authorizationState"] = erc20Method{rpcError: &answer}
				suite := WhenRequestingErc20TokenFromAFakeRpcBeforeEach(t, methods)

				_, err := suite.sut.TokenOf(context.Background(), erc20TestChainIdStr, erc20TestAsset)

				var unavailableErr *apperrors.UnavailableError
				assert.ErrorAs(t, err, &unavailableErr)
			})
		}
	})

	t.Run("Given the RPC fails while reading the EIP-712 domain", func(t *testing.T) {
		t.Parallel()

		methods := erc20ProbeMethods(t)
		methods["authorizationState"] = erc20Method{data: packErc20Output(t, "authorizationState", false)}
		methods["name"] = erc20Method{data: packErc20Output(t, "name", "USD Coin")}
		methods["version"] = erc20Method{fault: true}

		t.Run("Should return an unavailable error instead of falling back to permit2", func(t *testing.T) {
			t.Parallel()

			suite := WhenRequestingErc20TokenFromAFakeRpcBeforeEach(t, methods)

			token, err := suite.sut.TokenOf(context.Background(), erc20TestChainIdStr, erc20TestAsset)

			assert.Nil(t, token)
			var unavailableErr *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
		})
	})

	t.Run("Given the RPC fails on an ERC-20 read", func(t *testing.T) {
		t.Parallel()

		methods := erc20ProbeMethods(t)
		methods["symbol"] = erc20Method{fault: true}

		t.Run("Should return an unavailable error, not call the asset a non-token", func(t *testing.T) {
			t.Parallel()

			suite := WhenRequestingErc20TokenFromAFakeRpcBeforeEach(t, methods)

			_, err := suite.sut.TokenOf(context.Background(), erc20TestChainIdStr, erc20TestAsset)

			var unavailableErr *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
		})
	})

	t.Run("Given the RPC fails on name()", func(t *testing.T) {
		t.Parallel()

		methods := erc20ProbeMethods(t)
		methods["name"] = erc20Method{fault: true}

		t.Run("Should return an unavailable error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRequestingErc20TokenFromAFakeRpcBeforeEach(t, methods)

			_, err := suite.sut.TokenOf(context.Background(), erc20TestChainIdStr, erc20TestAsset)

			var unavailableErr *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &unavailableErr) {
				assert.Equal(t, "chain_rpc_unavailable", unavailableErr.Code)
			}
		})
	})

	t.Run("Given a plain ERC-20 token whose name() reverts", func(t *testing.T) {
		t.Parallel()

		methods := erc20ProbeMethods(t)

		t.Run("Should return the token with an empty name", func(t *testing.T) {
			t.Parallel()

			suite := WhenRequestingErc20TokenFromAFakeRpcBeforeEach(t, methods)

			token, err := suite.sut.TokenOf(context.Background(), erc20TestChainIdStr, erc20TestAsset)

			assert.NoError(t, err)
			assert.Empty(t, token.Name)
			assert.Equal(t, "USDC", token.Symbol)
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
