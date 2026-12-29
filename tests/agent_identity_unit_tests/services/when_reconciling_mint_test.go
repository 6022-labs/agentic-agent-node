package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_identity/models"
	identity_enums "github.com/6022-labs/agentic-agent-node/src/agent_identity/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/services"
	identity_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_identity/services/interfaces"
	repository_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_identity_mocks/repositories_mocks"
	interface_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_identity_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	runtime_common_mocks "github.com/6022-labs/agentic-agent-node/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/ethereum/go-ethereum/common"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenReconcilingMintTestingSuite struct {
	sut *services.RegistrationReconciler

	mockAgentCollectionRequester         *interface_mocks.MockAgentCollectionRequesterInterface
	mockAgentRepository                  *repository_mocks.MockAgentRepositoryInterface
	mockAgentRegistrationStateRepository *repository_mocks.MockAgentRegistrationStateRepositoryInterface
	mockAccessSynchronizer               *interface_mocks.MockAccessSynchronizerInterface
	mockUnitOfWorkFactory                *runtime_common_mocks.MockUnitOfWorkFactoryInterface
	mockUnitOfWork                       *runtime_common_mocks.MockUnitOfWorkInterface
}

func WhenReconcilingMintBeforeEach(t *testing.T) *WhenReconcilingMintTestingSuite {
	mockController := gomock.NewController(t)

	mockAgentCollectionRequester := interface_mocks.NewMockAgentCollectionRequesterInterface(mockController)
	mockAgentRepository := repository_mocks.NewMockAgentRepositoryInterface(mockController)
	mockAgentRegistrationStateRepository := repository_mocks.NewMockAgentRegistrationStateRepositoryInterface(
		mockController,
	)

	mockAccessSynchronizer := interface_mocks.NewMockAccessSynchronizerInterface(mockController)

	mockUnitOfWorkFactory := runtime_common_mocks.NewMockUnitOfWorkFactoryInterface(mockController)

	sut := services.NewRegistrationReconciler(
		mockAgentRepository,
		mockAgentCollectionRequester,
		mockAgentRegistrationStateRepository,
		mockAccessSynchronizer,
		mockUnitOfWorkFactory,
	)

	return &WhenReconcilingMintTestingSuite{
		sut:                                  sut,
		mockAgentCollectionRequester:         mockAgentCollectionRequester,
		mockAgentRepository:                  mockAgentRepository,
		mockAgentRegistrationStateRepository: mockAgentRegistrationStateRepository,
		mockAccessSynchronizer:               mockAccessSynchronizer,
		mockUnitOfWorkFactory:                mockUnitOfWorkFactory,
		mockUnitOfWork:                       newMockUnitOfWork(mockController),
	}
}

func TestWhenReconcilingMint(t *testing.T) {
	t.Parallel()

	t.Run("Given the chain read fails", func(t *testing.T) {
		t.Parallel()

		failure := errors.New("rpc down")

		initSuite := func(suite *WhenReconcilingMintTestingSuite) {
			suite.mockAgentCollectionRequester.EXPECT().
				InformationOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(identity_interfaces.OnChainAgentInfo{}, failure)
		}

		t.Run("Should propagate the error without writing the row", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingMintBeforeEach(t)
			initSuite(suite)

			_, _, err := suite.sut.ReconcileMint(
				context.Background(),
				model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(),
				nil,
				common_tests.RandomEthAddress(),
				5,
				nil,
			)

			assert.ErrorIs(t, err, failure)
		})
	})

	t.Run("Given the owner lookup fails", func(t *testing.T) {
		t.Parallel()

		failure := errors.New("rpc down")

		initSuite := func(suite *WhenReconcilingMintTestingSuite) {
			suite.mockAgentCollectionRequester.EXPECT().
				InformationOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(identity_interfaces.OnChainAgentInfo{}, nil)
			suite.mockAgentCollectionRequester.EXPECT().
				OwnerOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(common.Address{}, failure)
		}

		t.Run("Should propagate the error without writing the row", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingMintBeforeEach(t)
			initSuite(suite)

			_, _, err := suite.sut.ReconcileMint(
				context.Background(),
				model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(),
				nil,
				common_tests.RandomEthAddress(),
				5,
				nil,
			)

			assert.ErrorIs(t, err, failure)
		})
	})

	t.Run("Given opening the unit of work fails", func(t *testing.T) {
		t.Parallel()

		failure := errors.New("db down")

		initSuite := func(suite *WhenReconcilingMintTestingSuite) {
			suite.mockAgentCollectionRequester.EXPECT().
				InformationOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(identity_interfaces.OnChainAgentInfo{}, nil)
			suite.mockAgentCollectionRequester.EXPECT().
				OwnerOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(common_tests.RandomEthAddress(), nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(nil, failure)
		}

		t.Run("Should propagate the error without writing the row", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingMintBeforeEach(t)
			initSuite(suite)

			_, _, err := suite.sut.ReconcileMint(
				context.Background(),
				model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(),
				nil,
				common_tests.RandomEthAddress(),
				5,
				nil,
			)

			assert.ErrorIs(t, err, failure)
		})
	})

	t.Run("Given saving the agent fails", func(t *testing.T) {
		t.Parallel()

		failure := errors.New("db down")

		initSuite := func(suite *WhenReconcilingMintTestingSuite) {
			suite.mockAgentCollectionRequester.EXPECT().
				InformationOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(identity_interfaces.OnChainAgentInfo{}, nil)
			suite.mockAgentCollectionRequester.EXPECT().
				OwnerOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(common_tests.RandomEthAddress(), nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().
				Upsert(inUnitOfWork, gomock.Any()).
				Return(nil, failure)
		}

		t.Run("Should propagate the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingMintBeforeEach(t)
			initSuite(suite)

			_, _, err := suite.sut.ReconcileMint(
				context.Background(),
				model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(),
				nil,
				common_tests.RandomEthAddress(),
				5,
				nil,
			)

			assert.ErrorIs(t, err, failure)
		})
	})

	t.Run("Given saving the registration state fails", func(t *testing.T) {
		t.Parallel()

		failure := errors.New("db down")

		initSuite := func(suite *WhenReconcilingMintTestingSuite) {
			suite.mockAgentCollectionRequester.EXPECT().
				InformationOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(identity_interfaces.OnChainAgentInfo{}, nil)
			suite.mockAgentCollectionRequester.EXPECT().
				OwnerOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(common_tests.RandomEthAddress(), nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().
				Upsert(inUnitOfWork, gomock.Any()).
				Return(model_builders.NewAgentBuilder().Build(), nil)
			suite.mockAgentRegistrationStateRepository.EXPECT().
				Upsert(inUnitOfWork, gomock.Any()).
				Return(nil, failure)
		}

		t.Run("Should propagate the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingMintBeforeEach(t)
			initSuite(suite)

			_, _, err := suite.sut.ReconcileMint(
				context.Background(),
				model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(),
				nil,
				common_tests.RandomEthAddress(),
				5,
				nil,
			)

			assert.ErrorIs(t, err, failure)
		})
	})

	t.Run("Given a freshly minted token", func(t *testing.T) {
		t.Parallel()

		creator := common_tests.RandomEthAddress()
		nftOwner := common_tests.RandomEthAddress()

		initSuite := func(suite *WhenReconcilingMintTestingSuite) {
			suite.mockAgentCollectionRequester.EXPECT().
				InformationOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(identity_interfaces.OnChainAgentInfo{Creator: creator}, nil)
			suite.mockAgentCollectionRequester.EXPECT().
				OwnerOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(nftOwner, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().Upsert(inUnitOfWork, gomock.Any()).DoAndReturn(
				func(_ context.Context, a *models.Agent) (*models.Agent, error) { return a, nil })
			suite.mockAgentRegistrationStateRepository.EXPECT().Upsert(inUnitOfWork, gomock.Any()).DoAndReturn(
				func(_ context.Context, s *models.AgentRegistrationState) (*models.AgentRegistrationState, error) {
					return s, nil
				})
			suite.mockAccessSynchronizer.EXPECT().
				SyncOwner(inUnitOfWork, gomock.Any(), nftOwner.Hex()).
				Return(nil).
				Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil)
		}

		t.Run("Should write the tokenId + confirmed mint status onto the rows", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingMintBeforeEach(t)
			initSuite(suite)

			agent := model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build()
			savedAgent, savedState, err := suite.sut.ReconcileMint(
				context.Background(),
				agent,
				nil,
				common_tests.RandomEthAddress(),
				5,
				nil,
			)

			assert.NoError(t, err)
			assert.NotNil(t, savedAgent.CollectionTokenId)
			assert.Equal(t, uint64(5), *savedAgent.CollectionTokenId)
			assert.Equal(t, creator.Hex(), lo.FromPtr(savedAgent.Creator))
			assert.Equal(t, identity_enums.TransactionStatusConfirmed, savedState.MintStatus)
			assert.NotNil(t, savedState.MintedAt)
		})
	})

	t.Run("Given granting the owner access fails", func(t *testing.T) {
		t.Parallel()

		syncErr := errors.New("db down")

		initSuite := func(suite *WhenReconcilingMintTestingSuite) {
			suite.mockAgentCollectionRequester.EXPECT().
				InformationOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(identity_interfaces.OnChainAgentInfo{}, nil)
			suite.mockAgentCollectionRequester.EXPECT().
				OwnerOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(common_tests.RandomEthAddress(), nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().
				Upsert(inUnitOfWork, gomock.Any()).
				Return(model_builders.NewAgentBuilder().Build(), nil)
			suite.mockAgentRegistrationStateRepository.EXPECT().
				Upsert(inUnitOfWork, gomock.Any()).
				Return(model_builders.NewAgentRegistrationStateBuilder().Build(), nil)
			suite.mockAccessSynchronizer.EXPECT().
				SyncOwner(inUnitOfWork, gomock.Any(), gomock.Any()).
				Return(syncErr)
		}

		t.Run("Should propagate the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingMintBeforeEach(t)
			initSuite(suite)

			_, _, err := suite.sut.ReconcileMint(
				context.Background(),
				model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(),
				nil,
				common_tests.RandomEthAddress(),
				5,
				nil,
			)

			assert.ErrorIs(t, err, syncErr)
		})
	})

	t.Run("Given committing fails", func(t *testing.T) {
		t.Parallel()

		failure := errors.New("db down")

		initSuite := func(suite *WhenReconcilingMintTestingSuite) {
			suite.mockAgentCollectionRequester.EXPECT().
				InformationOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(identity_interfaces.OnChainAgentInfo{}, nil)
			suite.mockAgentCollectionRequester.EXPECT().
				OwnerOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(common_tests.RandomEthAddress(), nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().
				Upsert(inUnitOfWork, gomock.Any()).
				Return(model_builders.NewAgentBuilder().Build(), nil)
			suite.mockAgentRegistrationStateRepository.EXPECT().
				Upsert(inUnitOfWork, gomock.Any()).
				Return(model_builders.NewAgentRegistrationStateBuilder().Build(), nil)
			suite.mockAccessSynchronizer.EXPECT().
				SyncOwner(inUnitOfWork, gomock.Any(), gomock.Any()).
				Return(nil)
			suite.mockUnitOfWork.EXPECT().Commit().Return(failure)
		}

		t.Run("Should propagate the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingMintBeforeEach(t)
			initSuite(suite)

			_, _, err := suite.sut.ReconcileMint(
				context.Background(),
				model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(),
				nil,
				common_tests.RandomEthAddress(),
				5,
				nil,
			)

			assert.ErrorIs(t, err, failure)
		})
	})

	initSoulSuite := func(suite *WhenReconcilingMintTestingSuite) {
		suite.mockAgentCollectionRequester.EXPECT().
			InformationOf(gomock.Any(), gomock.Any(), uint64(5)).
			Return(identity_interfaces.OnChainAgentInfo{Creator: common_tests.RandomEthAddress()}, nil)
		suite.mockAgentCollectionRequester.EXPECT().
			OwnerOf(gomock.Any(), gomock.Any(), uint64(5)).
			Return(common_tests.RandomEthAddress(), nil)
		suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
		suite.mockAgentRepository.EXPECT().Upsert(inUnitOfWork, gomock.Any()).DoAndReturn(
			func(_ context.Context, a *models.Agent) (*models.Agent, error) { return a, nil })
		suite.mockAgentRegistrationStateRepository.EXPECT().Upsert(inUnitOfWork, gomock.Any()).DoAndReturn(
			func(_ context.Context, s *models.AgentRegistrationState) (*models.AgentRegistrationState, error) {
				return s, nil
			})
		suite.mockAccessSynchronizer.EXPECT().
			SyncOwner(inUnitOfWork, gomock.Any(), gomock.Any()).
			Return(nil)
		suite.mockUnitOfWork.EXPECT().Commit().Return(nil)
	}

	t.Run("Given the mint transaction is known", func(t *testing.T) {
		t.Parallel()

		txHash := "0xmint"

		initSuite := func(suite *WhenReconcilingMintTestingSuite) {
			suite.mockAgentCollectionRequester.EXPECT().
				InformationOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(identity_interfaces.OnChainAgentInfo{}, nil)
			suite.mockAgentCollectionRequester.EXPECT().
				OwnerOf(gomock.Any(), gomock.Any(), uint64(5)).
				Return(common_tests.RandomEthAddress(), nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().
				Upsert(inUnitOfWork, gomock.Any()).
				Return(model_builders.NewAgentBuilder().Build(), nil)
			suite.mockAgentRegistrationStateRepository.EXPECT().Upsert(inUnitOfWork, gomock.Any()).DoAndReturn(
				func(_ context.Context, s *models.AgentRegistrationState) (*models.AgentRegistrationState, error) {
					return s, nil
				})
			suite.mockAccessSynchronizer.EXPECT().
				SyncOwner(inUnitOfWork, gomock.Any(), gomock.Any()).
				Return(nil)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil)
		}

		t.Run("Should store its hash", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingMintBeforeEach(t)
			initSuite(suite)

			_, savedState, err := suite.sut.ReconcileMint(
				context.Background(),
				model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(),
				nil,
				common_tests.RandomEthAddress(),
				5,
				&txHash,
			)

			assert.NoError(t, err)
			assert.Equal(t, txHash, lo.FromPtr(savedState.MintTxHash))
		})
	})

	t.Run("Given no soul exists", func(t *testing.T) {
		t.Parallel()

		t.Run("Should compose the soul from the identity facts", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingMintBeforeEach(t)
			initSoulSuite(suite)

			agent := model_builders.NewAgentBuilder().
				WithName("Alice").
				WithEnsDomain("alice.agent.eth").
				WithAttributes(map[string]string{"specialty": "defi"}).
				Build()
			savedAgent, _, err := suite.sut.ReconcileMint(
				context.Background(),
				agent,
				nil,
				common_tests.RandomEthAddress(),
				5,
				nil,
			)

			assert.NoError(t, err)
			assert.Contains(t, lo.FromPtr(savedAgent.Soul), "### Core identity")
			assert.Contains(t, lo.FromPtr(savedAgent.Soul), "I am Alice")
			assert.Contains(t, lo.FromPtr(savedAgent.Soul), "alice.agent.eth")
			assert.Contains(t, lo.FromPtr(savedAgent.Soul), "### Values")
			assert.Contains(t, lo.FromPtr(savedAgent.Soul), "### Traits")
			assert.Contains(t, lo.FromPtr(savedAgent.Soul), "- specialty: defi")
			assert.Contains(t, lo.FromPtr(savedAgent.Soul), "### Communication style")
		})
	})

	t.Run("Given a soul already exists", func(t *testing.T) {
		t.Parallel()

		t.Run("Should recompute it from the current facts", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingMintBeforeEach(t)
			initSoulSuite(suite)

			agent := model_builders.NewAgentBuilder().
				WithName("Alice").
				WithSoul("stale persona").
				Build()

			savedAgent, _, err := suite.
				sut.
				ReconcileMint(context.Background(), agent, nil, common_tests.RandomEthAddress(), 5, nil)

			assert.NoError(t, err)
			assert.NotEqual(t, "stale persona", lo.FromPtr(savedAgent.Soul))
			assert.Contains(t, lo.FromPtr(savedAgent.Soul), "I am Alice")
		})
	})
}
