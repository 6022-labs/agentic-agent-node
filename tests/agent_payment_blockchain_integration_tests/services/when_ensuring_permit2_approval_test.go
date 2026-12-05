package services_test

import (
	"context"
	"math/big"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment_blockchain/abi"
	payment_factory "github.com/6022-labs/agentic-agent-node/src/agent_payment_blockchain/factory"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment_blockchain/services"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/6022-labs/agentic-agent-node/src/runtime_common/helper"
	"github.com/6022-labs/agentic-agent-node/tests/agent_payment_blockchain_integration_tests/fixtures"
	"github.com/6022-labs/agentic-agent-node/tests/agent_payment_blockchain_mocks/factory_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	runtime_metrics_mocks "github.com/6022-labs/agentic-agent-node/tests/runtime_common_mocks/metrics_mocks/interfaces_mocks"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenEnsuringPermit2ApprovalTestingSuite struct {
	anvilAccountSettings container_builders.AnvilAccountSettings
	client               *ethclient.Client
	tokenAddress         common.Address
	token                *abi.Erc20
	sut                  *services.Permit2ApprovalEnsurer

	mockTransactorFactory *interfaces_mocks.MockTransactorFactoryInterface
}

func WhenEnsuringPermit2ApprovalBeforeEach(t *testing.T) *WhenEnsuringPermit2ApprovalTestingSuite {
	anvilAccountSettings := container_builders.GetAnvilContainerBuilder().Create()

	client, err := ethclient.Dial(anvilAccountSettings.HttpUrl)
	if err != nil {
		t.Fatalf("failed to dial anvil: %v", err)
	}
	t.Cleanup(client.Close)

	tokenAddress, err := fixtures.DeployErc20(
		context.Background(),
		client,
		anvilAccountSettings,
		fixtures.Erc20WithoutDomain,
		"Plain Token",
		"PLAIN",
	)
	if err != nil {
		t.Fatalf("failed to deploy the token: %v", err)
	}
	token, err := abi.NewErc20(tokenAddress, client)
	if err != nil {
		t.Fatalf("failed to bind the token: %v", err)
	}

	mockController := gomock.NewController(t)

	mockBlockchainRpcMetrics := runtime_metrics_mocks.NewMockBlockchainRpcMetricsInterface(mockController)
	mockBlockchainRpcMetrics.EXPECT().
		RecordRequest(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()
	mockTransactorFactory := interfaces_mocks.NewMockTransactorFactoryInterface(mockController)

	return &WhenEnsuringPermit2ApprovalTestingSuite{
		anvilAccountSettings: anvilAccountSettings,
		client:               client,
		tokenAddress:         tokenAddress,
		token:                token,
		sut: services.NewPermit2ApprovalEnsurer(
			payment_factory.NewEthClientFactory(evmChainsSettings(anvilAccountSettings), mockBlockchainRpcMetrics),
			mockTransactorFactory,
			zap.NewNop(),
		),
		mockTransactorFactory: mockTransactorFactory,
	}
}

func (s *WhenEnsuringPermit2ApprovalTestingSuite) network() string {
	return "eip155:" + s.anvilAccountSettings.ChainId
}

// transactor signs as the suite's anvil account, the wallet whose Permit2 allowance is ensured.
func (s *WhenEnsuringPermit2ApprovalTestingSuite) transactor(t *testing.T) *bind.TransactOpts {
	key, err := crypto.HexToECDSA(s.anvilAccountSettings.PrivateKeyHex)
	if err != nil {
		t.Fatalf("failed to read the anvil key: %v", err)
	}
	transactor, err := bind.NewKeyedTransactorWithChainID(
		key,
		new(big.Int).SetUint64(s.anvilAccountSettings.ChainIdUint),
	)
	if err != nil {
		t.Fatalf("failed to build the transactor: %v", err)
	}
	return transactor
}

func (s *WhenEnsuringPermit2ApprovalTestingSuite) expectTransactor(t *testing.T) {
	s.mockTransactorFactory.EXPECT().
		Create(gomock.Any(), s.anvilAccountSettings.ChainIdUint).
		Return(s.transactor(t), nil).
		AnyTimes()
}

// allowPermit2 gives the wallet an existing Permit2 allowance before the ensurer runs.
func (s *WhenEnsuringPermit2ApprovalTestingSuite) allowPermit2(t *testing.T, amount *big.Int) {
	tx, err := s.token.Approve(s.transactor(t), common.HexToAddress(x402.Permit2ContractAddress), amount)
	if err != nil {
		t.Fatalf("failed to approve permit2: %v", err)
	}
	if err := helper.WaitForSuccess(context.Background(), s.client, tx); err != nil {
		t.Fatalf("failed to mine the permit2 approval: %v", err)
	}
}

func (s *WhenEnsuringPermit2ApprovalTestingSuite) permit2Allowance(t *testing.T) string {
	allowance, err := s.token.Allowance(
		&bind.CallOpts{},
		s.anvilAccountSettings.Address,
		common.HexToAddress(x402.Permit2ContractAddress),
	)
	if err != nil {
		t.Fatalf("failed to read the permit2 allowance: %v", err)
	}
	return allowance.String()
}

// permit2Approvals lists the amounts the wallet approved to Permit2, oldest first.
func (s *WhenEnsuringPermit2ApprovalTestingSuite) permit2Approvals(t *testing.T) []string {
	iterator, err := s.token.FilterApproval(
		&bind.FilterOpts{},
		[]common.Address{s.anvilAccountSettings.Address},
		[]common.Address{common.HexToAddress(x402.Permit2ContractAddress)},
	)
	if err != nil {
		t.Fatalf("failed to read the permit2 approvals: %v", err)
	}
	defer func() { _ = iterator.Close() }()

	var amounts []string
	for iterator.Next() {
		amounts = append(amounts, iterator.Event.Value.String())
	}
	return amounts
}

func (s *WhenEnsuringPermit2ApprovalTestingSuite) nonce(t *testing.T) uint64 {
	nonce, err := s.client.NonceAt(context.Background(), s.anvilAccountSettings.Address, nil)
	if err != nil {
		t.Fatalf("failed to read the wallet nonce: %v", err)
	}
	return nonce
}

func TestWhenEnsuringPermit2Approval(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("Given the wallet already allows at least the amount", func(t *testing.T) {
		t.Parallel()

		t.Run("Should send no transaction", func(t *testing.T) {
			t.Parallel()

			suite := WhenEnsuringPermit2ApprovalBeforeEach(t)
			suite.allowPermit2(t, big.NewInt(50000))
			suite.expectTransactor(t)
			nonce := suite.nonce(t)

			err := suite.sut.EnsureApproval(ctx, suite.network(), suite.tokenAddress.Hex(), big.NewInt(10000))

			assert.NoError(t, err)
			assert.Equal(t, nonce, suite.nonce(t))
		})

		t.Run("Should treat an exactly-equal allowance as sufficient", func(t *testing.T) {
			t.Parallel()

			suite := WhenEnsuringPermit2ApprovalBeforeEach(t)
			suite.allowPermit2(t, big.NewInt(10000))
			suite.expectTransactor(t)
			nonce := suite.nonce(t)

			err := suite.sut.EnsureApproval(ctx, suite.network(), suite.tokenAddress.Hex(), big.NewInt(10000))

			assert.NoError(t, err)
			assert.Equal(t, nonce, suite.nonce(t))
		})
	})

	t.Run("Given a network that is not CAIP-2", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse before touching the chain", func(t *testing.T) {
			t.Parallel()

			suite := WhenEnsuringPermit2ApprovalBeforeEach(t)

			err := suite.sut.EnsureApproval(
				ctx,
				suite.anvilAccountSettings.ChainId,
				suite.tokenAddress.Hex(),
				big.NewInt(10000),
			)

			assert.ErrorContains(t, err, "CAIP-2")
		})
	})

	t.Run("Given a network with no RPC configured", func(t *testing.T) {
		t.Parallel()

		t.Run("Should fail before signing anything", func(t *testing.T) {
			t.Parallel()

			suite := WhenEnsuringPermit2ApprovalBeforeEach(t)

			err := suite.sut.EnsureApproval(ctx, "eip155:1", suite.tokenAddress.Hex(), big.NewInt(10000))

			assert.ErrorContains(t, err, "no RPC configured for chain 1")
		})
	})

	t.Run("Given the wallet is not bootstrapped", func(t *testing.T) {
		t.Parallel()

		t.Run("Should propagate the failure rather than sign an unusable approval", func(t *testing.T) {
			t.Parallel()

			suite := WhenEnsuringPermit2ApprovalBeforeEach(t)
			suite.mockTransactorFactory.EXPECT().
				Create(gomock.Any(), suite.anvilAccountSettings.ChainIdUint).
				Return(nil, assert.AnError)

			err := suite.sut.EnsureApproval(ctx, suite.network(), suite.tokenAddress.Hex(), big.NewInt(10000))

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given an asset with no contract code", func(t *testing.T) {
		t.Parallel()

		t.Run("Should fail without sending a transaction", func(t *testing.T) {
			t.Parallel()

			suite := WhenEnsuringPermit2ApprovalBeforeEach(t)
			suite.expectTransactor(t)
			nonce := suite.nonce(t)

			err := suite.sut.EnsureApproval(
				ctx,
				suite.network(),
				common_tests.RandomEthAddress().Hex(),
				big.NewInt(10000),
			)

			assert.ErrorContains(t, err, "failed to read permit2 allowance")
			assert.Equal(t, nonce, suite.nonce(t))
		})
	})

	t.Run("Given no existing allowance", func(t *testing.T) {
		t.Parallel()

		t.Run("Should approve Permit2 for the maximum, not just the amount", func(t *testing.T) {
			t.Parallel()

			suite := WhenEnsuringPermit2ApprovalBeforeEach(t)
			suite.expectTransactor(t)

			err := suite.sut.EnsureApproval(ctx, suite.network(), suite.tokenAddress.Hex(), big.NewInt(10000))

			assert.NoError(t, err)
			assert.Equal(t, math.MaxBig256.String(), suite.permit2Allowance(t))
		})
	})

	t.Run("Given a non-zero allowance below the amount", func(t *testing.T) {
		t.Parallel()

		// Tokens like USDT revert on a non-zero to non-zero change.
		t.Run("Should clear it to zero before granting the maximum", func(t *testing.T) {
			t.Parallel()

			suite := WhenEnsuringPermit2ApprovalBeforeEach(t)
			suite.allowPermit2(t, big.NewInt(500))
			suite.expectTransactor(t)

			err := suite.sut.EnsureApproval(ctx, suite.network(), suite.tokenAddress.Hex(), big.NewInt(10000))

			assert.NoError(t, err)
			assert.Equal(t, []string{"500", "0", math.MaxBig256.String()}, suite.permit2Approvals(t))
		})
	})

	t.Run("Given the wallet cannot pay to clear the existing allowance", func(t *testing.T) {
		t.Parallel()

		t.Run("Should fail without granting the maximum", func(t *testing.T) {
			t.Parallel()

			suite := WhenEnsuringPermit2ApprovalBeforeEach(t)
			suite.allowPermit2(t, big.NewInt(500))
			container_builders.GetAnvilContainerBuilder().Drain(suite.anvilAccountSettings.Address)
			suite.expectTransactor(t)

			err := suite.sut.EnsureApproval(ctx, suite.network(), suite.tokenAddress.Hex(), big.NewInt(10000))

			assert.ErrorContains(t, err, "failed to clear the existing permit2 allowance")
			assert.Equal(t, "500", suite.permit2Allowance(t))
		})
	})

	t.Run("Given the wallet cannot pay for the approval", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the failure", func(t *testing.T) {
			t.Parallel()

			suite := WhenEnsuringPermit2ApprovalBeforeEach(t)
			container_builders.GetAnvilContainerBuilder().Drain(suite.anvilAccountSettings.Address)
			suite.expectTransactor(t)

			err := suite.sut.EnsureApproval(ctx, suite.network(), suite.tokenAddress.Hex(), big.NewInt(10000))

			assert.ErrorContains(t, err, "failed to approve permit2")
			assert.Equal(t, "0", suite.permit2Allowance(t))
		})
	})

	t.Run("Given the canonical Permit2 address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should be the same on every chain, as CREATE2 guarantees", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, "0x000000000022D473030F116dDEE9F6B43aC78BA3", x402.Permit2ContractAddress)
		})
	})
}
