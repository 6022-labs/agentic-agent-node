package services_test

import (
	"context"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_identity/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/services"
	identity_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/tests/agent_identity_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenSigningEip191MessageTestingSuite struct {
	sut *services.Eip191Signer

	mockAgentResolver            *interfaces_mocks.MockAgentResolverInterface
	mockWalletCredentialsStorage *interfaces_mocks.MockWalletCredentialsStorageInterface
	walletPrivateKeyHex          string
}

func WhenSigningEip191MessageBeforeEach(t *testing.T) *WhenSigningEip191MessageTestingSuite {
	mockController := gomock.NewController(t)

	mockAgentResolver := interfaces_mocks.NewMockAgentResolverInterface(mockController)
	mockWalletCredentialsStorage := interfaces_mocks.NewMockWalletCredentialsStorageInterface(mockController)

	key, err := crypto.GenerateKey()
	assert.NoError(t, err)

	return &WhenSigningEip191MessageTestingSuite{
		sut: services.NewEip191Signer(
			mockAgentResolver,
			mockWalletCredentialsStorage,
		),
		mockAgentResolver:            mockAgentResolver,
		mockWalletCredentialsStorage: mockWalletCredentialsStorage,
		walletPrivateKeyHex:          hex.EncodeToString(crypto.FromECDSA(key)),
	}
}

func TestWhenSigningEip191Message(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("Given the agent row cannot be read", func(t *testing.T) {
		t.Parallel()

		t.Run("Should propagate the failure", func(t *testing.T) {
			t.Parallel()

			suite := WhenSigningEip191MessageBeforeEach(t)
			suite.mockAgentResolver.EXPECT().Get(gomock.Any()).Return(nil, errors.New("db down"))

			signature, err := suite.sut.SignMessage(ctx, "message")

			assert.Empty(t, signature)
			assert.ErrorContains(t, err, "db down")
		})
	})

	t.Run("Given the wallet is not bootstrapped", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSigningEip191MessageTestingSuite) {
			agent := model_builders.NewAgentBuilder().Build()
			suite.mockAgentResolver.EXPECT().Get(gomock.Any()).Return(agent, nil)
			suite.mockWalletCredentialsStorage.EXPECT().
				GetForId(gomock.Any(), agent.Id.String(), enums.AddressTypeEvm).
				Return(nil, false, nil)
		}

		t.Run("Should fail rather than sign with a generated key", func(t *testing.T) {
			t.Parallel()

			suite := WhenSigningEip191MessageBeforeEach(t)
			initSuite(suite)

			signature, err := suite.sut.SignMessage(ctx, "message")

			assert.Empty(t, signature)
			assert.ErrorContains(t, err, "not bootstrapped")
		})
	})

	t.Run("Given a message and a bootstrapped wallet", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSigningEip191MessageTestingSuite) {
			agent := model_builders.NewAgentBuilder().Build()
			suite.mockAgentResolver.EXPECT().Get(gomock.Any()).Return(agent, nil).AnyTimes()
			suite.mockWalletCredentialsStorage.EXPECT().
				GetForId(gomock.Any(), agent.Id.String(), enums.AddressTypeEvm).
				Return(&identity_interfaces.WalletCredentials{PrivateKeyHex: suite.walletPrivateKeyHex}, true, nil).
				AnyTimes()
		}

		t.Run("Should produce a signature that recovers to the wallet address", func(t *testing.T) {
			t.Parallel()

			suite := WhenSigningEip191MessageBeforeEach(t)
			initSuite(suite)

			signature, err := suite.sut.SignMessage(ctx, "agent.example wants you to sign in")
			assert.NoError(t, err)
			address, err := suite.sut.WalletAddress(ctx)
			assert.NoError(t, err)

			raw, err := hex.DecodeString(signature[2:])
			assert.NoError(t, err)
			assert.Contains(t, []byte{27, 28}, raw[crypto.RecoveryIDOffset])
			raw[crypto.RecoveryIDOffset] -= 27
			publicKey, err := crypto.SigToPub(accounts.TextHash([]byte("agent.example wants you to sign in")), raw)
			assert.NoError(t, err)
			assert.Equal(t, address, crypto.PubkeyToAddress(*publicKey))
		})
	})

}
