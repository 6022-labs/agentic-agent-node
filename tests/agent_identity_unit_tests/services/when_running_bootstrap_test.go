package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_identity/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/services"
	identity_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_identity/services/interfaces"
	metrics_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_identity_mocks/metrics_mocks/interfaces_mocks"
	repository_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_identity_mocks/repositories_mocks"
	interface_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_identity_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenRunningBootstrapTestingSuite struct {
	sut *services.BootstrapRunner

	mockAgentRepository          *repository_mocks.MockAgentRepositoryInterface
	mockAgentAddressRepository   *repository_mocks.MockAgentAddressRepositoryInterface
	mockWalletCredentialsStorage *interface_mocks.MockWalletCredentialsStorageInterface
	mockAccessSynchronizer       *interface_mocks.MockAccessSynchronizerInterface
	mockAgentChainRecoverer      *interface_mocks.MockAgentChainRecovererInterface
	mockEnsPublisher             *interface_mocks.MockEnsPublisherInterface
}

func WhenRunningBootstrapBeforeEach(t *testing.T) *WhenRunningBootstrapTestingSuite {
	mockController := gomock.NewController(t)

	mockAgentRepository := repository_mocks.NewMockAgentRepositoryInterface(mockController)
	mockAgentAddressRepository := repository_mocks.NewMockAgentAddressRepositoryInterface(mockController)
	mockWalletCredentialsStorage := interface_mocks.NewMockWalletCredentialsStorageInterface(mockController)
	mockAccessSynchronizer := interface_mocks.NewMockAccessSynchronizerInterface(mockController)
	mockAgentChainRecoverer := interface_mocks.NewMockAgentChainRecovererInterface(mockController)
	mockEnsPublisher := interface_mocks.NewMockEnsPublisherInterface(mockController)

	mockBootstrapMetrics := metrics_mocks.NewMockBootstrapMetricsInterface(mockController)
	mockBootstrapMetrics.EXPECT().RecordBootstrapSucceeded(gomock.Any()).AnyTimes()
	mockBootstrapMetrics.EXPECT().RecordBootstrapFailed(gomock.Any()).AnyTimes()

	sut := services.NewBootstrapRunner(
		zap.NewNop(),
		mockAgentRepository,
		mockAgentAddressRepository,
		mockWalletCredentialsStorage,
		mockAccessSynchronizer,
		mockAgentChainRecoverer,
		mockEnsPublisher,
		mockBootstrapMetrics,
	)

	return &WhenRunningBootstrapTestingSuite{
		sut:                          sut,
		mockAgentRepository:          mockAgentRepository,
		mockAgentAddressRepository:   mockAgentAddressRepository,
		mockWalletCredentialsStorage: mockWalletCredentialsStorage,
		mockAccessSynchronizer:       mockAccessSynchronizer,
		mockAgentChainRecoverer:      mockAgentChainRecoverer,
		mockEnsPublisher:             mockEnsPublisher,
	}
}

// expectEnsRefresh returns a channel closed when the background ENS refresh runs.
func expectEnsRefresh(suite *WhenRunningBootstrapTestingSuite) chan struct{} {
	done := make(chan struct{})
	suite.mockEnsPublisher.EXPECT().PublishRuntimeRecords(gomock.Any()).DoAndReturn(
		func(_ context.Context) error {
			close(done)
			return nil
		})
	return done
}

func waitForEnsRefresh(t *testing.T, done chan struct{}) {
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("ENS runtime records refresh was not triggered")
	}
}

// expectWalletsReady stubs a generated wallet and address row per chain family.
func expectWalletsReady(suite *WhenRunningBootstrapTestingSuite) {
	cred := &identity_interfaces.WalletCredentials{PrivateKeyHex: "pk", Address: "addr"}
	suite.mockWalletCredentialsStorage.EXPECT().
		GetOrGenerateForId(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(cred, nil).
		AnyTimes()
	suite.mockAgentAddressRepository.EXPECT().Upsert(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	suite.mockAccessSynchronizer.EXPECT().
		SyncAgentWallet(gomock.Any(), gomock.Any(), "addr").
		Return(nil).
		Times(1)
}

func TestWhenRunningBootstrap(t *testing.T) {
	t.Parallel()

	t.Run("Given ensuring the agent fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should error without touching the wallet", func(t *testing.T) {
			t.Parallel()

			suite := WhenRunningBootstrapBeforeEach(t)
			suite.mockAgentRepository.EXPECT().Get(gomock.Any()).Return(nil, errors.New("db down"))

			err := suite.sut.Run(context.Background())

			assert.ErrorContains(t, err, "db down")
		})
	})

	t.Run("Given a wallet cannot be readied", func(t *testing.T) {
		t.Parallel()

		t.Run("Should propagate the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRunningBootstrapBeforeEach(t)
			agent := model_builders.NewAgentBuilder().Build()
			suite.mockAgentRepository.EXPECT().Get(gomock.Any()).Return(agent, nil)
			suite.mockWalletCredentialsStorage.EXPECT().
				GetOrGenerateForId(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, errors.New("vault down"))

			err := suite.sut.Run(context.Background())

			assert.ErrorContains(t, err, "vault down")
		})
	})

	t.Run("Given granting the agent wallet access fails", func(t *testing.T) {
		t.Parallel()

		syncErr := errors.New("db down")

		initSuite := func(suite *WhenRunningBootstrapTestingSuite) {
			suite.mockAgentRepository.EXPECT().Get(gomock.Any()).Return(model_builders.NewAgentBuilder().Build(), nil)
			suite.mockWalletCredentialsStorage.EXPECT().
				GetOrGenerateForId(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&identity_interfaces.WalletCredentials{PrivateKeyHex: "pk", Address: "addr"}, nil).
				AnyTimes()
			suite.mockAgentAddressRepository.EXPECT().Upsert(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
			suite.mockAccessSynchronizer.EXPECT().
				SyncAgentWallet(gomock.Any(), gomock.Any(), "addr").
				Return(syncErr)
		}

		t.Run("Should propagate the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRunningBootstrapBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Run(context.Background())

			assert.ErrorIs(t, err, syncErr)
		})
	})

	t.Run("Given the chain recovery fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRunningBootstrapTestingSuite) chan struct{} {
			agent := model_builders.NewAgentBuilder().Build()
			suite.mockAgentRepository.EXPECT().Get(gomock.Any()).Return(agent, nil)
			expectWalletsReady(suite)
			suite.mockAgentChainRecoverer.EXPECT().Recover(gomock.Any()).Return(false, errors.New("chain down"))
			return expectEnsRefresh(suite)
		}

		t.Run("Should swallow the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRunningBootstrapBeforeEach(t)
			done := initSuite(suite)

			err := suite.sut.Run(context.Background())

			assert.NoError(t, err)
			waitForEnsRefresh(t, done)
		})
	})

	t.Run("Given an agent row already exists", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRunningBootstrapTestingSuite) chan struct{} {
			agent := model_builders.NewAgentBuilder().Build()
			suite.mockAgentRepository.EXPECT().Get(gomock.Any()).Return(agent, nil)
			expectWalletsReady(suite)
			suite.mockAgentChainRecoverer.EXPECT().Recover(gomock.Any()).Return(false, nil)
			return expectEnsRefresh(suite)
		}

		t.Run("Should not create another agent", func(t *testing.T) {
			t.Parallel()

			suite := WhenRunningBootstrapBeforeEach(t)
			done := initSuite(suite)

			err := suite.sut.Run(context.Background())

			assert.NoError(t, err)
			waitForEnsRefresh(t, done)
		})
	})

	t.Run("Given no agent row exists", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRunningBootstrapTestingSuite) chan struct{} {
			created := model_builders.NewAgentBuilder().Build()
			suite.mockAgentRepository.EXPECT().Get(gomock.Any()).Return(nil, nil)
			suite.mockAgentRepository.EXPECT().Upsert(gomock.Any(), &models.Agent{}).Return(created, nil)
			expectWalletsReady(suite)
			suite.mockAgentChainRecoverer.EXPECT().Recover(gomock.Any()).Return(false, nil)
			return expectEnsRefresh(suite)
		}

		t.Run("Should create an empty agent draft before readying the wallets", func(t *testing.T) {
			t.Parallel()

			suite := WhenRunningBootstrapBeforeEach(t)
			done := initSuite(suite)

			err := suite.sut.Run(context.Background())

			assert.NoError(t, err)
			waitForEnsRefresh(t, done)
		})
	})
}
