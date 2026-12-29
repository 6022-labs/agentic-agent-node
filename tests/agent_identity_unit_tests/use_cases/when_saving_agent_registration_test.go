package use_cases_test

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_identity/models"
	identity_enums "github.com/6022-labs/agentic-agent-node/src/agent_identity/models/enums"
	identity_services "github.com/6022-labs/agentic-agent-node/src/agent_identity/services"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/settings"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/use_cases/responses"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	runtime_common_repositories "github.com/6022-labs/agentic-agent-node/src/runtime_common/repositories"
	runtime_common_settings "github.com/6022-labs/agentic-agent-node/src/runtime_common/settings"
	repository_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_identity_mocks/repositories_mocks"
	interface_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_identity_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	runtime_common_mocks "github.com/6022-labs/agentic-agent-node/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenSavingAgentRegistrationTestingSuite struct {
	sut *use_cases.SaveAgentRegistration

	mockAgentRepository                  *repository_mocks.MockAgentRepositoryInterface
	mockAgentAddressRepository           *repository_mocks.MockAgentAddressRepositoryInterface
	mockAgentRegistrationStateRepository *repository_mocks.MockAgentRegistrationStateRepositoryInterface
	mockAgentCollectionsManagerRequester *interface_mocks.MockAgentCollectionsManagerRequesterInterface
	mockAgentCollectionRequester         *interface_mocks.MockAgentCollectionRequesterInterface
	mockWalletCredentialsStorage         *interface_mocks.MockWalletCredentialsStorageInterface
	mockGenerateAgentImages              *interface_mocks.MockGenerateAgentImagesInterface
	mockIPFSFileStorage                  *interface_mocks.MockIPFSFileStorageInterface
	mockToken6022Requester               *interface_mocks.MockToken6022RequesterInterface
	mockUnitOfWorkFactory                *runtime_common_mocks.MockUnitOfWorkFactoryInterface
	mockUnitOfWork                       *runtime_common_mocks.MockUnitOfWorkInterface
	unitOfWorkCtx                        context.Context
}

func WhenSavingAgentRegistrationBeforeEach(t *testing.T) *WhenSavingAgentRegistrationTestingSuite {
	mockController := gomock.NewController(t)

	mockAgentRepository := repository_mocks.NewMockAgentRepositoryInterface(mockController)
	mockAgentAddressRepository := repository_mocks.NewMockAgentAddressRepositoryInterface(mockController)
	mockAgentRegistrationStateRepository := repository_mocks.NewMockAgentRegistrationStateRepositoryInterface(
		mockController,
	)
	mockAgentCollectionsManagerRequester := interface_mocks.NewMockAgentCollectionsManagerRequesterInterface(
		mockController,
	)
	mockAgentCollectionRequester := interface_mocks.NewMockAgentCollectionRequesterInterface(mockController)
	mockWalletCredentialsStorage := interface_mocks.NewMockWalletCredentialsStorageInterface(mockController)
	mockGenerateAgentImages := interface_mocks.NewMockGenerateAgentImagesInterface(mockController)
	mockIPFSFileStorage := interface_mocks.NewMockIPFSFileStorageInterface(mockController)
	mockToken6022Requester := interface_mocks.NewMockToken6022RequesterInterface(mockController)

	mockUnitOfWorkFactory := runtime_common_mocks.NewMockUnitOfWorkFactoryInterface(mockController)
	mockUnitOfWork, unitOfWorkCtx := newMockUnitOfWork(mockController)

	agentIdentitySettings := &settings.AgentIdentitySettings{
		RuntimeUrl:    "https://agent.example.com",
		EnsBaseDomain: "6022.eth",
	}
	// 84532 is reachable but has no creator, so it is not identity-capable.
	evmChainsSettings := &runtime_common_settings.EvmChainsSettings{
		"80002": {ChainId: "80002", HttpUrl: "http://localhost:8545"},
		"84532": {ChainId: "84532", HttpUrl: "http://localhost:8546"},
	}
	agentCollectionCreatorsSettings := &runtime_common_settings.AgentCollectionCreatorsSettings{
		"80002": common_tests.RandomEthAddress(),
	}

	sut := use_cases.NewSaveAgentRegistration(
		mockAgentRepository,
		mockAgentAddressRepository,
		mockAgentRegistrationStateRepository,
		mockAgentCollectionsManagerRequester,
		mockAgentCollectionRequester,
		mockWalletCredentialsStorage,
		mockGenerateAgentImages,
		mockIPFSFileStorage,
		mockToken6022Requester,
		identity_services.NewEnsDomainBuilder(agentIdentitySettings),
		identity_services.NewRuntimeRecordsProvider(agentIdentitySettings),
		mockUnitOfWorkFactory,
		evmChainsSettings,
		agentCollectionCreatorsSettings,
	)

	return &WhenSavingAgentRegistrationTestingSuite{
		sut:                                  sut,
		mockAgentRepository:                  mockAgentRepository,
		mockAgentAddressRepository:           mockAgentAddressRepository,
		mockAgentRegistrationStateRepository: mockAgentRegistrationStateRepository,
		mockAgentCollectionsManagerRequester: mockAgentCollectionsManagerRequester,
		mockAgentCollectionRequester:         mockAgentCollectionRequester,
		mockWalletCredentialsStorage:         mockWalletCredentialsStorage,
		mockGenerateAgentImages:              mockGenerateAgentImages,
		mockIPFSFileStorage:                  mockIPFSFileStorage,
		mockToken6022Requester:               mockToken6022Requester,
		mockUnitOfWorkFactory:                mockUnitOfWorkFactory,
		mockUnitOfWork:                       mockUnitOfWork,
		unitOfWorkCtx:                        unitOfWorkCtx,
	}
}

func validSaveRequest(t *testing.T) *requests.SaveAgentRegistrationRequest {
	return &requests.SaveAgentRegistrationRequest{
		ChainIdRequest:    requests.ChainIdRequest{ChainId: "80002"},
		CollectionAddress: common_tests.RandomEthAddress().Hex(),
		Owner:             common_tests.RandomEthAddress().Hex(),
		Name:              "alice",
		Image:             newMultipartFileHeader(t, []byte("fake-image"), "image/png"),
		AttributesRaw:     `{"role":"expert"}`,
	}
}

func TestWhenSavingAgentRegistration(t *testing.T) {
	t.Parallel()

	t.Run("Given an invalid request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)

			request := validSaveRequest(t)
			request.Name = ""

			_, err := suite.sut.Execute(context.Background(), request)

			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
		})
	})

	t.Run("Given a chain the node has no RPC for", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on chainId without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)

			request := validSaveRequest(t)
			request.ChainId = "999999"

			_, err := suite.sut.Execute(context.Background(), request)

			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Equal(t, "chainId", validationErr.Field)
		})
	})

	t.Run("Given a reachable chain with no collection creator", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on chainId without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)

			request := validSaveRequest(t)
			request.ChainId = "84532"

			_, err := suite.sut.Execute(context.Background(), request)

			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Equal(t, "chainId", validationErr.Field)
		})
	})

	t.Run("Given the collection check fails", func(t *testing.T) {
		t.Parallel()

		request := validSaveRequest(t)
		rpcErr := errors.New("rpc down")
		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(false, rpcErr)
		}

		t.Run("Should return an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(context.Background(), request)

			var target *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &target) {
				assert.Equal(t, "collection_check_failed", target.Code)
				assert.Equal(t, "failed to check the collection", target.Message)
			}
			assert.ErrorIs(t, err, rpcErr)
		})
	})

	t.Run("Given the collection is not governed by the manager", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(false, nil)
		}

		t.Run("Should return a validation error on collectionAddress", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(context.Background(), validSaveRequest(t))

			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Equal(t, "collectionAddress", validationErr.Field)
		})
	})

	t.Run("Given a minted agent saved with another chain", func(t *testing.T) {
		t.Parallel()

		collection := common_tests.RandomEthAddress().Hex()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithChainId("1").WithCollectionAddress(collection).Build(), nil)
		}

		t.Run("Should return a validation error on chainId", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			request := validSaveRequest(t)
			request.CollectionAddress = collection

			_, err := suite.sut.Execute(context.Background(), request)

			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Equal(t, "chainId", validationErr.Field)
		})
	})

	t.Run("Given a minted agent saved with another collection", func(t *testing.T) {
		t.Parallel()

		collection := common_tests.RandomEthAddress().Hex()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().Build(), nil)
		}

		t.Run("Should return a validation error on collectionAddress", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			request := validSaveRequest(t)
			request.CollectionAddress = collection

			_, err := suite.sut.Execute(context.Background(), request)

			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Equal(t, "collectionAddress", validationErr.Field)
		})
	})

	t.Run("Given the agent lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(nil, errors.New("db down"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			request := validSaveRequest(t)
			request.Image = nil

			_, err := suite.sut.Execute(context.Background(), request)

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "agent_lookup_failed", appErr.Code)
		})
	})

	t.Run("Given no agent row exists", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(nil, nil)
		}

		t.Run("Should return an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			request := validSaveRequest(t)
			request.Image = nil

			_, err := suite.sut.Execute(context.Background(), request)

			var appErr *apperrors.UnavailableError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "wallet_not_ready", appErr.Code)
		})
	})

	t.Run("Given the collection name read fails", func(t *testing.T) {
		t.Parallel()

		request := validSaveRequest(t)
		rpcErr := errors.New("rpc down")
		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("", rpcErr)
		}

		t.Run("Should return an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(context.Background(), request)

			var target *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &target) {
				assert.Equal(t, "collection_check_failed", target.Code)
				assert.Equal(t, "failed to check the collection", target.Message)
			}
			assert.ErrorIs(t, err, rpcErr)
		})
	})

	t.Run("Given no owner before the agent is minted", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)
		}

		t.Run("Should return a validation error on owner", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			request := validSaveRequest(t)
			request.Owner = ""

			_, err := suite.sut.Execute(context.Background(), request)

			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Equal(t, "owner", validationErr.Field)
		})
	})

	t.Run("Given a minted agent saved by a wallet that is not its owner", func(t *testing.T) {
		t.Parallel()

		nftOwner := common_tests.RandomEthAddress().Hex()
		creator := common_tests.RandomEthAddress().Hex()
		collection := common_tests.RandomEthAddress().Hex()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().
					WithOwner(nftOwner).
					WithCreator(creator).
					WithCollectionAddress(collection).
					WithImages(map[string]string{"default": "QmKept"}).
					Build(), nil)
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"}, nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().
				Get(suite.unitOfWorkCtx, runtime_common_repositories.ToLock).
				Return(model_builders.NewAgentBuilder().Build(), nil)
			suite.mockAgentRepository.EXPECT().
				Upsert(suite.unitOfWorkCtx, gomock.Cond(func(agent *models.Agent) bool {
					return *agent.Owner == nftOwner && *agent.Creator == creator
				})).
				DoAndReturn(func(_ context.Context, a *models.Agent) (*models.Agent, error) { return a, nil }).
				Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil)
			suite.mockAgentRegistrationStateRepository.EXPECT().
				GetByAgentId(gomock.Any(), gomock.Any()).
				Return(nil, nil)
			suite.mockAgentRegistrationStateRepository.EXPECT().
				Upsert(gomock.Any(), gomock.Any()).
				Return(model_builders.NewAgentRegistrationStateBuilder().Build(), nil)
		}

		t.Run("Should keep the on-chain owner and creator", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			request := validSaveRequest(t)
			request.CollectionAddress = collection
			request.Image = nil

			_, err := suite.sut.Execute(context.Background(), request)

			assert.NoError(t, err)
		})
	})

	t.Run("Given the agent addresses lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(nil, errors.New("db down"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			request := validSaveRequest(t)
			request.Image = nil

			_, err := suite.sut.Execute(context.Background(), request)

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "agent_addresses_lookup_failed", appErr.Code)
		})
	})

	t.Run("Given no stored images and no new image is uploaded", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on image", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)

			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().WithImages(map[string]string{}).Build(), nil)
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"}, nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)

			request := validSaveRequest(t)
			request.Image = nil

			_, err := suite.sut.Execute(context.Background(), request)

			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Equal(t, "image", validationErr.Field)
		})
	})

	t.Run("Given an existing draft with images and no new image is uploaded", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep the stored images without regenerating them", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)

			kept := map[string]string{"default": "QmKept", "icon": "QmKeptIcon"}
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().WithImages(kept).Build(), nil)
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"}, nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().
				Get(suite.unitOfWorkCtx, runtime_common_repositories.ToLock).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentRepository.EXPECT().Upsert(suite.unitOfWorkCtx, gomock.Any()).DoAndReturn(
				func(_ context.Context, a *models.Agent) (*models.Agent, error) { return a, nil })
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil)
			suite.mockAgentRegistrationStateRepository.EXPECT().
				GetByAgentId(gomock.Any(), gomock.Any()).
				Return(nil, nil)
			suite.mockAgentRegistrationStateRepository.EXPECT().Upsert(gomock.Any(), gomock.Any()).DoAndReturn(
				func(_ context.Context, s *models.AgentRegistrationState) (*models.AgentRegistrationState, error) {
					return s, nil
				})

			request := validSaveRequest(t)
			request.Image = nil

			resp, err := suite.sut.Execute(context.Background(), request)

			// Image generation and IPFS upload mocks are absent on purpose: a call fails the test.
			assert.NoError(t, err)
			assert.Equal(t, kept, resp.Images)
		})
	})

	t.Run("Given the token decimals read fails", func(t *testing.T) {
		t.Parallel()

		request := validSaveRequest(t)
		rpcErr := errors.New("rpc down")
		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"}, nil)
			suite.mockToken6022Requester.EXPECT().
				BalanceOf(gomock.Any(), gomock.Any()).
				Return(big.NewInt(0), nil).
				Times(2)
			suite.mockToken6022Requester.EXPECT().Decimals().Return(uint8(0), rpcErr)
		}

		t.Run("Should return an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(context.Background(), request)

			var target *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &target) {
				assert.Equal(t, "token_read_failed", target.Code)
				assert.Equal(t, "failed to read the creator's token balance", target.Message)
			}
			assert.ErrorIs(t, err, rpcErr)
		})
	})

	t.Run("Given the image upload fails", func(t *testing.T) {
		t.Parallel()

		request := validSaveRequest(t)
		ipfsErr := errors.New("ipfs down")
		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"}, nil)
			suite.mockToken6022Requester.EXPECT().
				BalanceOf(gomock.Any(), gomock.Any()).
				Return(big.NewInt(0), nil).
				Times(2)
			suite.mockToken6022Requester.EXPECT().Decimals().Return(uint8(18), nil)
			suite.mockGenerateAgentImages.EXPECT().
				Generate(gomock.Any()).
				Return(map[string][]byte{"default": []byte("a")}, nil)
			suite.mockIPFSFileStorage.EXPECT().UploadFile(gomock.Any(), gomock.Any()).Return(nil, ipfsErr)
		}

		t.Run("Should return an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(context.Background(), request)

			var target *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &target) {
				assert.Equal(t, "image_upload_failed", target.Code)
				assert.Equal(t, "failed to upload the image", target.Message)
			}
			assert.ErrorIs(t, err, ipfsErr)
		})
	})

	t.Run("Given opening the unit of work fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"}, nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(nil, errors.New("db down"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			request := validSaveRequest(t)
			request.Image = nil

			_, err := suite.sut.Execute(context.Background(), request)

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "agent_save_failed", appErr.Code)
		})
	})

	t.Run("Given the agent re-read fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"}, nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().
				Get(suite.unitOfWorkCtx, runtime_common_repositories.ToLock).
				Return(nil, errors.New("db down"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			request := validSaveRequest(t)
			request.Image = nil

			_, err := suite.sut.Execute(context.Background(), request)

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "agent_lookup_failed", appErr.Code)
		})
	})

	t.Run("Given the agent was minted during the save", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"}, nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().
				Get(suite.unitOfWorkCtx, runtime_common_repositories.ToLock).
				Return(model_builders.NewAgentBuilder().Build(), nil)
		}

		t.Run("Should return a ConflictError with registration_changed", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			request := validSaveRequest(t)
			request.Image = nil

			_, err := suite.sut.Execute(context.Background(), request)

			var appErr *apperrors.ConflictError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "registration_changed", appErr.Code)
		})
	})

	t.Run("Given the mint was proposed during the save", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"}, nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().
				Get(suite.unitOfWorkCtx, runtime_common_repositories.ToLock).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().WithProposalId(3).Build(), nil)
		}

		t.Run("Should return a ConflictError with registration_changed", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			request := validSaveRequest(t)
			request.Image = nil

			_, err := suite.sut.Execute(context.Background(), request)

			var appErr *apperrors.ConflictError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "registration_changed", appErr.Code)
		})
	})

	t.Run("Given saving the agent fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"}, nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().
				Get(suite.unitOfWorkCtx, runtime_common_repositories.ToLock).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentRepository.EXPECT().
				Upsert(suite.unitOfWorkCtx, gomock.Any()).
				Return(nil, errors.New("db down"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			request := validSaveRequest(t)
			request.Image = nil

			_, err := suite.sut.Execute(context.Background(), request)

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "agent_save_failed", appErr.Code)
		})
	})

	t.Run("Given committing fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"}, nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().
				Get(suite.unitOfWorkCtx, runtime_common_repositories.ToLock).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentRepository.EXPECT().
				Upsert(suite.unitOfWorkCtx, gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockUnitOfWork.EXPECT().Commit().Return(errors.New("db down"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			request := validSaveRequest(t)
			request.Image = nil

			_, err := suite.sut.Execute(context.Background(), request)

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "agent_save_failed", appErr.Code)
		})
	})

	t.Run("Given the registration state lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"}, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().
				Get(suite.unitOfWorkCtx, runtime_common_repositories.ToLock).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentRepository.EXPECT().
				Upsert(suite.unitOfWorkCtx, gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil)
			suite.mockAgentRegistrationStateRepository.EXPECT().
				GetByAgentId(gomock.Any(), gomock.Any()).
				Return(nil, errors.New("db down"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			request := validSaveRequest(t)
			request.Image = nil

			_, err := suite.sut.Execute(context.Background(), request)

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "state_lookup_failed", appErr.Code)
		})
	})

	t.Run("Given saving the registration state fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"}, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().
				Get(suite.unitOfWorkCtx, runtime_common_repositories.ToLock).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentRepository.EXPECT().
				Upsert(suite.unitOfWorkCtx, gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil)
			suite.mockAgentRegistrationStateRepository.EXPECT().
				GetByAgentId(gomock.Any(), gomock.Any()).
				Return(nil, nil)
			suite.mockAgentRegistrationStateRepository.EXPECT().
				Upsert(gomock.Any(), gomock.Any()).
				Return(nil, errors.New("db down"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			request := validSaveRequest(t)
			request.Image = nil

			_, err := suite.sut.Execute(context.Background(), request)

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "state_save_failed", appErr.Code)
		})
	})

	t.Run("Given the collection is known and the wallet is ready", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("80002", gomock.Any()).
				Return(true, nil)
			suite.mockAgentRepository.EXPECT().
				Get(gomock.Any()).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"}, nil)
			suite.mockAgentCollectionRequester.EXPECT().CollectionName("80002", gomock.Any()).Return("squad", nil)
			suite.mockToken6022Requester.EXPECT().BalanceOf("80002", gomock.Any()).Return(big.NewInt(1_000_000), nil)
			// $6022 balance is summed across reachable chains; unreadable ones are skipped.
			suite.mockToken6022Requester.EXPECT().BalanceOf("84532", gomock.Any()).Return(nil, assert.AnError)
			suite.mockToken6022Requester.EXPECT().Decimals().Return(uint8(18), nil)
			cid := "QmCid"
			suite.mockGenerateAgentImages.EXPECT().
				Generate(gomock.Any()).
				Return(map[string][]byte{"default": []byte("a"), "icon": []byte("b")}, nil)
			suite.mockIPFSFileStorage.EXPECT().UploadFile(gomock.Any(), gomock.Any()).Return(&cid, nil).Times(2)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil)
			suite.mockAgentRepository.EXPECT().
				Get(suite.unitOfWorkCtx, runtime_common_repositories.ToLock).
				Return(model_builders.NewAgentBuilder().WithoutCollectionTokenId().Build(), nil)
			suite.mockAgentRepository.EXPECT().Upsert(suite.unitOfWorkCtx, gomock.Any()).DoAndReturn(
				func(_ context.Context, a *models.Agent) (*models.Agent, error) { return a, nil })
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil)
			suite.mockAgentRegistrationStateRepository.EXPECT().
				GetByAgentId(gomock.Any(), gomock.Any()).
				Return(nil, nil)
			suite.mockAgentRegistrationStateRepository.EXPECT().Upsert(gomock.Any(), gomock.Any()).DoAndReturn(
				func(_ context.Context, s *models.AgentRegistrationState) (*models.AgentRegistrationState, error) {
					return s, nil
				})
		}

		t.Run("Should return Ok with the stored draft", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(context.Background(), validSaveRequest(t))

			assert.NoError(t, err)
			assert.Equal(t, "alice", resp.Name)
			assert.Equal(t, "alice.squad.80002.6022.eth", resp.EnsDomain)
			assert.Equal(t, string(identity_enums.TransactionStatusPending), resp.MintStatus)
			assert.Equal(t, "QmCid", resp.Images["default"])
			assert.Equal(t, "QmCid", resp.Images["icon"])
			assert.Equal(t, []responses.KeyValue{{Key: "url", Value: "https://agent.example.com"}}, resp.EnsRecords)
		})
	})
}
