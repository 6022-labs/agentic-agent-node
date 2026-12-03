package services_test

import (
	"context"
	"math/big"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment_blockchain/factory"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment_blockchain/services"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/runtime_common/settings"
	metrics_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/runtime_common_mocks/metrics_mocks/interfaces_mocks"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

const (
	erc20TestAsset      = "0x41E94Eb019C0762f9Bfcf9Fb1E58725BfB0e7582"
	erc20TestChainId    = int64(80002)
	erc20TestChainIdStr = "80002"
)

type WhenRequestingErc20TokenTestingSuite struct {
	sut *services.Erc20Requester
}

// WhenRequestingErc20TokenBeforeEach points the validator at a fake RPC scripted with the given answers.
func WhenRequestingErc20TokenBeforeEach(
	t *testing.T,
	methods map[string]erc20Method,
	hasCode bool,
) *WhenRequestingErc20TokenTestingSuite {
	server := newErc20RpcServer(t, methods, hasCode)
	t.Cleanup(server.Close)

	chains := settings.EvmChainsSettings{
		erc20TestChainIdStr: {ChainId: erc20TestChainIdStr, HttpUrl: server.URL},
	}

	mockMetrics := metrics_interfaces_mocks.NewMockBlockchainRpcMetricsInterface(gomock.NewController(t))
	mockMetrics.EXPECT().
		RecordRequest(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	return &WhenRequestingErc20TokenTestingSuite{
		sut: services.NewErc20Requester(factory.NewEthClientFactory(&chains, mockMetrics)),
	}
}

func TestWhenRequestingErc20Token(t *testing.T) {
	t.Parallel()

	t.Run("Given the address is not a contract", func(t *testing.T) {
		t.Parallel()

		// An EOA answers eth_call with empty data and has no code.
		methods := map[string]erc20Method{"decimals": {empty: true}}

		t.Run("Should reject the address as not deployed", func(t *testing.T) {
			t.Parallel()

			suite := WhenRequestingErc20TokenBeforeEach(t, methods, false)

			_, err := suite.sut.TokenOf(context.Background(), erc20TestChainIdStr, erc20TestAsset)

			assert.ErrorContains(t, err, "no contract deployed")
		})
	})

	t.Run("Given the asset is not an ERC-20 contract", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject the asset", func(t *testing.T) {
			t.Parallel()

			suite := WhenRequestingErc20TokenBeforeEach(t, map[string]erc20Method{}, true)

			_, err := suite.sut.TokenOf(context.Background(), erc20TestChainIdStr, erc20TestAsset)

			assert.ErrorContains(t, err, "no ERC-20 token answers decimals()")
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

			suite := WhenRequestingErc20TokenBeforeEach(t, methods, true)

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

			suite := WhenRequestingErc20TokenBeforeEach(t, methods, true)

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

			suite := WhenRequestingErc20TokenBeforeEach(t, methods, true)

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

			suite := WhenRequestingErc20TokenBeforeEach(t, methods, true)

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

			suite := WhenRequestingErc20TokenBeforeEach(t, methods, true)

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

	t.Run("Given an EIP-2612 token exposes eip712Domain but not authorizationState", func(t *testing.T) {
		t.Parallel()

		methods := erc20ProbeMethods(t)
		methods["eip712Domain"] = erc20Method{data: packErc20Output(t, "eip712Domain",
			[1]byte{0x0f}, "Permit Token", "1", big.NewInt(erc20TestChainId),
			common.HexToAddress(erc20TestAsset), [32]byte{}, []*big.Int{})}
		methods["name"] = erc20Method{data: packErc20Output(t, "name", "Permit Token")}
		methods["version"] = erc20Method{data: packErc20Output(t, "version", "1")}
		methods["DOMAIN_SEPARATOR"] = erc20Method{
			data: packErc20Output(t, "DOMAIN_SEPARATOR", eip712DomainSeparator(t, "Permit Token", "1")),
		}

		t.Run("Should use permit2 with no domain", func(t *testing.T) {
			t.Parallel()

			suite := WhenRequestingErc20TokenBeforeEach(t, methods, true)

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

			suite := WhenRequestingErc20TokenBeforeEach(t, methods, true)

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
				suite := WhenRequestingErc20TokenBeforeEach(t, methods, true)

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
				suite := WhenRequestingErc20TokenBeforeEach(t, methods, true)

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

			suite := WhenRequestingErc20TokenBeforeEach(t, methods, true)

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

			suite := WhenRequestingErc20TokenBeforeEach(t, methods, true)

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

			suite := WhenRequestingErc20TokenBeforeEach(t, methods, true)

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

			suite := WhenRequestingErc20TokenBeforeEach(t, methods, true)

			token, err := suite.sut.TokenOf(context.Background(), erc20TestChainIdStr, erc20TestAsset)

			assert.NoError(t, err)
			assert.Empty(t, token.Name)
			assert.Equal(t, "USDC", token.Symbol)
		})
	})

	t.Run("Given a plain ERC-20 token", func(t *testing.T) {
		t.Parallel()

		methods := erc20ProbeMethods(t)
		methods["name"] = erc20Method{data: packErc20Output(t, "name", "USD Coin")}

		t.Run("Should return the token's name, symbol and decimals", func(t *testing.T) {
			t.Parallel()

			suite := WhenRequestingErc20TokenBeforeEach(t, methods, true)

			token, err := suite.sut.TokenOf(context.Background(), erc20TestChainIdStr, erc20TestAsset)

			assert.NoError(t, err)
			assert.Equal(t, "USD Coin", token.Name)
			assert.Equal(t, "USDC", token.Symbol)
			assert.Equal(t, uint8(6), token.Decimals)
		})

		t.Run("Should use permit2 with no domain", func(t *testing.T) {
			t.Parallel()

			suite := WhenRequestingErc20TokenBeforeEach(t, methods, true)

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
}
