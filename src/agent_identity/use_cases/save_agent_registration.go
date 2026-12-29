package use_cases

import (
	"context"
	"io"
	"math/big"
	"mime/multipart"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_identity/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/repositories"
	identity_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	runtime_common_repositories "github.com/6022-labs/agentic-agent-node/src/runtime_common/repositories"
	runtime_common_interfaces "github.com/6022-labs/agentic-agent-node/src/runtime_common/services/interfaces"
	runtime_common_settings "github.com/6022-labs/agentic-agent-node/src/runtime_common/settings"
	"github.com/ethereum/go-ethereum/common"
	"github.com/samber/lo"
)

// SaveAgentRegistration upserts the agent draft the connected wallet filled in,
// binding it to the node's bootstrap wallet, and seeds the registration state.
// On every save it (re)frames the uploaded base image into the collection's
// "default"/"icon" set, pins them to IPFS, and stores the resulting CIDs.
type SaveAgentRegistration struct {
	agentRepository                  repositories.AgentRepositoryInterface
	agentAddressRepository           repositories.AgentAddressRepositoryInterface
	agentRegistrationStateRepository repositories.AgentRegistrationStateRepositoryInterface
	agentCollectionsManagerRequester identity_interfaces.AgentCollectionsManagerRequesterInterface
	agentCollectionRequester         identity_interfaces.AgentCollectionRequesterInterface
	walletCredentialsStorage         identity_interfaces.WalletCredentialsStorageInterface
	generateAgentImages              identity_interfaces.GenerateAgentImagesInterface
	ipfsFileStorage                  identity_interfaces.IPFSFileStorageInterface
	token6022Requester               identity_interfaces.Token6022RequesterInterface
	ensDomainBuilder                 identity_interfaces.EnsDomainBuilderInterface
	runtimeRecordsProvider           identity_interfaces.RuntimeRecordsProviderInterface
	unitOfWorkFactory                runtime_common_interfaces.UnitOfWorkFactoryInterface
	evmChainsSettings                *runtime_common_settings.EvmChainsSettings
	agentCollectionCreatorsSettings  *runtime_common_settings.AgentCollectionCreatorsSettings
}

func NewSaveAgentRegistration(
	agentRepository repositories.AgentRepositoryInterface,
	agentAddressRepository repositories.AgentAddressRepositoryInterface,
	agentRegistrationStateRepository repositories.AgentRegistrationStateRepositoryInterface,
	agentCollectionsManagerRequester identity_interfaces.AgentCollectionsManagerRequesterInterface,
	agentCollectionRequester identity_interfaces.AgentCollectionRequesterInterface,
	walletCredentialsStorage identity_interfaces.WalletCredentialsStorageInterface,
	generateAgentImages identity_interfaces.GenerateAgentImagesInterface,
	ipfsFileStorage identity_interfaces.IPFSFileStorageInterface,
	token6022Requester identity_interfaces.Token6022RequesterInterface,
	ensDomainBuilder identity_interfaces.EnsDomainBuilderInterface,
	runtimeRecordsProvider identity_interfaces.RuntimeRecordsProviderInterface,
	unitOfWorkFactory runtime_common_interfaces.UnitOfWorkFactoryInterface,
	evmChainsSettings *runtime_common_settings.EvmChainsSettings,
	agentCollectionCreatorsSettings *runtime_common_settings.AgentCollectionCreatorsSettings,
) *SaveAgentRegistration {
	return &SaveAgentRegistration{
		agentRepository:                  agentRepository,
		agentAddressRepository:           agentAddressRepository,
		agentRegistrationStateRepository: agentRegistrationStateRepository,
		agentCollectionsManagerRequester: agentCollectionsManagerRequester,
		agentCollectionRequester:         agentCollectionRequester,
		walletCredentialsStorage:         walletCredentialsStorage,
		generateAgentImages:              generateAgentImages,
		ipfsFileStorage:                  ipfsFileStorage,
		token6022Requester:               token6022Requester,
		ensDomainBuilder:                 ensDomainBuilder,
		runtimeRecordsProvider:           runtimeRecordsProvider,
		unitOfWorkFactory:                unitOfWorkFactory,
		evmChainsSettings:                evmChainsSettings,
		agentCollectionCreatorsSettings:  agentCollectionCreatorsSettings,
	}
}

func (u *SaveAgentRegistration) Execute(
	ctx context.Context,
	req *requests.SaveAgentRegistrationRequest,
) (*responses.AgentRegistrationResponse, error) {
	if err := req.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	// Identity-capable = reachable + a creator is deployed.
	if !u.evmChainsSettings.Has(req.ChainId) {
		return nil, errors.NewValidationError("chainId", "node has no RPC for this chain")
	}
	if _, ok := u.agentCollectionCreatorsSettings.AddressFor(req.ChainId); !ok {
		return nil, errors.NewValidationError("chainId", "no agent collection creator is deployed on this chain")
	}

	collection := common.HexToAddress(req.CollectionAddress)

	known, err := u.agentCollectionsManagerRequester.IsKnownCollection(req.ChainId, collection)
	if err != nil {
		return nil, errors.NewUnavailableError("collection_check_failed", "failed to check the collection", err)
	}
	if !known {
		return nil, errors.NewValidationError("collectionAddress", "collection is not governed by the manager")
	}

	existing, err := u.agentRepository.Get(ctx)
	if err != nil {
		return nil, errors.NewInternalError("agent_lookup_failed", err)
	}
	if existing == nil {
		return nil, errors.NewUnavailableError("wallet_not_ready", "node wallet has not been bootstrapped yet", nil)
	}

	if err := u.refuseMintedMove(existing, req.ChainId, collection); err != nil {
		return nil, err
	}

	collectionName, err := u.agentCollectionRequester.CollectionName(req.ChainId, collection)
	if err != nil {
		return nil, errors.NewUnavailableError("collection_check_failed", "failed to check the collection", err)
	}

	owner, creator, err := u.resolveOwnership(existing, req.Owner)
	if err != nil {
		return nil, err
	}

	agent := &models.Agent{
		ChainId:           lo.ToPtr(req.ChainId),
		CollectionAddress: collection.Hex(),
		Name:              lo.ToPtr(req.Name),
		CloneOf:           req.CloneOf,
		EnsDomain:         lo.ToPtr(u.ensDomainBuilder.Build(req.Name, collectionName, req.ChainId)),
		Creator:           creator,
		Owner:             owner,
		Attributes:        req.Attributes,
	}
	// Preserve an already-minted identity when the form is edited again.
	agent.CollectionTokenId = existing.CollectionTokenId
	agent.ProposalId = existing.ProposalId

	addresses, err := u.agentAddressRepository.GetAllByAgentId(ctx, existing.Id)
	if err != nil {
		return nil, errors.NewInternalError("agent_addresses_lookup_failed", err)
	}

	agent.Images, err = u.resolveImages(agent, existing, addresses, common.HexToAddress(lo.FromPtr(creator)), req.Image)
	if err != nil {
		return nil, err
	}

	saved, err := u.saveUnlessMinted(ctx, existing, agent)
	if err != nil {
		return nil, err
	}

	state, err := u.agentRegistrationStateRepository.GetByAgentId(ctx, saved.Id)
	if err != nil {
		return nil, errors.NewInternalError("state_lookup_failed", err)
	}
	if state == nil {
		state, err = u.agentRegistrationStateRepository.Upsert(ctx, &models.AgentRegistrationState{
			AgentId:           saved.Id,
			MintStatus:        enums.TransactionStatusPending,
			EnsRegistryStatus: enums.TransactionStatusPending,
		})
		if err != nil {
			return nil, errors.NewInternalError("state_save_failed", err)
		}
	}

	resp := &responses.AgentRegistrationResponse{}
	resp.FromModel(saved, addresses, state, u.runtimeRecordsProvider.RuntimeRecords())
	return resp, nil
}

// saveUnlessMinted re-reads the row: a mint confirmed or proposed during the slow image upload must not be overwritten.
func (u *SaveAgentRegistration) saveUnlessMinted(
	ctx context.Context,
	existing, agent *models.Agent,
) (*models.Agent, error) {
	unitOfWork, err := u.unitOfWorkFactory.Start(ctx)
	if err != nil {
		return nil, errors.NewInternalError("agent_save_failed", err)
	}
	defer func() { _ = unitOfWork.Rollback() }()

	current, err := u.agentRepository.Get(unitOfWork.Context(), runtime_common_repositories.ToLock)
	if err != nil {
		return nil, errors.NewInternalError("agent_lookup_failed", err)
	}
	if lo.FromPtr(current.CollectionTokenId) != lo.FromPtr(existing.CollectionTokenId) ||
		lo.FromPtr(current.ProposalId) != lo.FromPtr(existing.ProposalId) {
		return nil, errors.NewConflictError(
			"registration_changed",
			"the mint moved forward during the save, reload and try again",
		)
	}

	saved, err := u.agentRepository.Upsert(unitOfWork.Context(), agent)
	if err != nil {
		return nil, errors.NewInternalError("agent_save_failed", err)
	}
	if err := unitOfWork.Commit(); err != nil {
		return nil, errors.NewInternalError("agent_save_failed", err)
	}
	return saved, nil
}

// refuseMintedMove pins a minted agent to its NFT: the owner's access follows whoever holds that token.
func (u *SaveAgentRegistration) refuseMintedMove(
	existing *models.Agent,
	chainId string,
	collection common.Address,
) error {
	if existing.CollectionTokenId == nil {
		return nil
	}
	if lo.FromPtr(existing.ChainId) != chainId {
		return errors.NewValidationError("chainId", "cannot change once the agent is minted")
	}
	if common.HexToAddress(existing.CollectionAddress) != collection {
		return errors.NewValidationError("collectionAddress", "cannot change once the agent is minted")
	}
	return nil
}

// resolveOwnership names the caller owner of a draft; once minted only the chain says who owns the agent.
func (u *SaveAgentRegistration) resolveOwnership(existing *models.Agent, caller string) (*string, *string, error) {
	if existing.CollectionTokenId != nil {
		return existing.Owner, existing.Creator, nil
	}
	if caller == "" {
		return nil, nil, errors.NewValidationError("owner", "is required before the agent is minted")
	}
	return &caller, &caller, nil
}

func (u *SaveAgentRegistration) resolveImages(
	agent, existing *models.Agent,
	addresses map[enums.AddressType]string,
	creator common.Address,
	baseImage *multipart.FileHeader,
) (map[string]string, error) {
	if baseImage != nil {
		return u.buildImages(agent, addresses, creator, baseImage)
	}
	if len(existing.Images) > 0 {
		return existing.Images, nil
	}
	return nil, errors.NewValidationError("image", "is required")
}

// buildImages frames the uploaded base image, pins each rendered variant to
// IPFS, and returns the CID per image key (what the mint stores on-chain).
func (u *SaveAgentRegistration) buildImages(
	agent *models.Agent,
	addresses map[enums.AddressType]string,
	creator common.Address,
	baseImage *multipart.FileHeader,
) (map[string]string, error) {
	wallets := []string{}
	for _, addressType := range enums.GetAllAddressTypes() {
		if address := addresses[addressType]; address != "" {
			wallets = append(wallets, address)
		}
	}

	baseBytes, err := readMultipartFile(baseImage)
	if err != nil {
		return nil, errors.NewValidationError("image", "could not read uploaded image: "+err.Error())
	}
	mimeType := baseImage.Header.Get("Content-Type")

	stars, err := u.computeStars(creator)
	if err != nil {
		return nil, errors.NewUnavailableError("token_read_failed", "failed to read the creator's token balance", err)
	}

	generated, err := u.generateAgentImages.Generate(identity_interfaces.GenerateImageParams{
		Name:              lo.FromPtr(agent.Name),
		EnsDomain:         lo.FromPtr(agent.EnsDomain),
		Role:              agent.Attributes["role"],
		Creator:           creator.Hex(),
		BaseImageBytes:    baseBytes,
		BaseImageMimeType: mimeType,
		Wallets:           wallets,
		CreatedAt:         time.Now(),
		Stars:             stars,
	})
	if err != nil {
		return nil, errors.NewInternalError("image_generation_failed", err)
	}

	images := make(map[string]string, len(generated))
	for key, bytes := range generated {
		cid, err := u.ipfsFileStorage.UploadFile(bytes, lo.FromPtr(agent.EnsDomain))
		if err != nil {
			return nil, errors.NewUnavailableError("image_upload_failed", "failed to upload the image", err)
		}
		images[key] = *cid
	}
	return images, nil
}

// computeStars maps the creator's $6022 balance to a 0-8 rating by whole-token
// digit count. The balance is summed across every reachable chain, best-effort
// (chains that fail to read are skipped).
func (u *SaveAgentRegistration) computeStars(creator common.Address) (uint8, error) {
	total := new(big.Int)
	for _, chainId := range u.evmChainsSettings.ChainIds() {
		balance, err := u.token6022Requester.BalanceOf(chainId, creator)
		if err != nil {
			continue
		}
		total.Add(total, balance)
	}

	decimals, err := u.token6022Requester.Decimals()
	if err != nil {
		return 0, err
	}

	whole := total.String()
	if len(whole) <= int(decimals) {
		return 0, nil
	}

	return min(uint8(len(whole)-int(decimals)), 8), nil
}

// readMultipartFile opens an uploaded file and reads its bytes.
func readMultipartFile(header *multipart.FileHeader) ([]byte, error) {
	file, err := header.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}
