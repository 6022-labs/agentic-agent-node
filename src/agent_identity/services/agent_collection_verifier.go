package services

import (
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/models"
	identity_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	runtime_common_settings "github.com/6022-labs/agentic-agent-node/src/runtime_common/settings"
)

type AgentCollectionVerifier struct {
	agentCollectionsManagersSettings *runtime_common_settings.AgentCollectionsManagersSettings
	agentCollectionsManagerRequester identity_interfaces.AgentCollectionsManagerRequesterInterface
}

func NewAgentCollectionVerifier(
	agentCollectionsManagersSettings *runtime_common_settings.AgentCollectionsManagersSettings,
	agentCollectionsManagerRequester identity_interfaces.AgentCollectionsManagerRequesterInterface,
) *AgentCollectionVerifier {
	return &AgentCollectionVerifier{
		agentCollectionsManagersSettings: agentCollectionsManagersSettings,
		agentCollectionsManagerRequester: agentCollectionsManagerRequester,
	}
}

func (v *AgentCollectionVerifier) VerifyAll(collections []models.AgentCollectionRef) (int, error) {
	verified := map[models.AgentCollectionRef]bool{}
	for i, collection := range collections {
		if verified[collection] {
			continue
		}
		if err := v.verify(collection); err != nil {
			return i, err
		}
		verified[collection] = true
	}
	return -1, nil
}

func (v *AgentCollectionVerifier) verify(collection models.AgentCollectionRef) error {
	// Managers are only listed for chains with an RPC, so this covers both.
	if _, found := v.agentCollectionsManagersSettings.AddressFor(collection.ChainId); !found {
		return errors.ErrCollectionChainUnreachable
	}
	known, err := v.agentCollectionsManagerRequester.IsKnownCollection(collection.ChainId, collection.Address)
	if err != nil {
		return errors.NewUnavailableError("collection_lookup_failed", "could not read the collection", err)
	}
	if !known {
		return errors.ErrUnknownCollection
	}
	return nil
}
