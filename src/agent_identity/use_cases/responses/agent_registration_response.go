package responses

import (
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/models/enums"
	identity_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_identity/services/interfaces"
	"github.com/samber/lo"
)

// AgentRegistrationResponse is the stored draft + on-chain status; Addresses maps AddressType to each wallet address.
type AgentRegistrationResponse struct {
	ChainId           string                       `json:"chainId"`
	CollectionAddress string                       `json:"collectionAddress"`
	TokenId           *uint64                      `json:"tokenId"`
	ProposalId        *uint64                      `json:"proposalId"`
	Name              string                       `json:"name"`
	CloneOf           *uint64                      `json:"cloneOf"`
	Owner             string                       `json:"owner"`
	Addresses         map[enums.AddressType]string `json:"addresses"`
	EnsDomain         string                       `json:"ensDomain"`
	Images            map[string]string            `json:"images"`
	Attributes        map[string]string            `json:"attributes"`
	MintStatus        string                       `json:"mintStatus"`
	EnsStatus         string                       `json:"ensStatus"`
	// EnsRecords is what the agent's ENS name should publish, not what it publishes now.
	EnsRecords []KeyValue `json:"ensRecords"`
}

func (r *AgentRegistrationResponse) FromModel(
	agent *models.Agent,
	addresses map[enums.AddressType]string,
	state *models.AgentRegistrationState,
	ensRecords []identity_interfaces.EnsRecord,
) {
	owner := ""
	if agent.Owner != nil {
		owner = *agent.Owner
	}
	r.ChainId = lo.FromPtr(agent.ChainId)
	r.CollectionAddress = agent.CollectionAddress
	r.TokenId = agent.CollectionTokenId
	r.ProposalId = agent.ProposalId
	r.Name = lo.FromPtr(agent.Name)
	r.CloneOf = agent.CloneOf
	r.Owner = owner
	r.Addresses = addresses
	r.EnsDomain = lo.FromPtr(agent.EnsDomain)
	r.Images = agent.Images
	r.Attributes = agent.Attributes
	r.EnsRecords = lo.Map(ensRecords, func(record identity_interfaces.EnsRecord, _ int) KeyValue {
		return KeyValue{Key: record.Key, Value: record.Value}
	})
	if state != nil {
		r.MintStatus = state.MintStatus.String()
		r.EnsStatus = state.EnsRegistryStatus.String()
	}
}
