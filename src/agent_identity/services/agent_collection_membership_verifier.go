package services

import (
	"strings"
	"sync"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_identity/models/enums"
	identity_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/settings"
	"github.com/ethereum/go-ethereum/common"
)

// maxCollectionMemberships bounds the cache against callers with fresh wallets.
const maxCollectionMemberships = 10_000

type collectionMembershipKey struct {
	chainId    string
	collection common.Address
	address    common.Address
}

type collectionMembership struct {
	member    bool
	expiresAt time.Time
}

// AgentCollectionMembershipVerifier caches each answer for the TTL.
type AgentCollectionMembershipVerifier struct {
	agentCollectionRequester identity_interfaces.AgentCollectionRequesterInterface
	ttl                      time.Duration
	now                      func() time.Time

	mu          sync.Mutex
	memberships map[collectionMembershipKey]collectionMembership
	lastPurge   time.Time
}

func NewAgentCollectionMembershipVerifier(
	agentCollectionRequester identity_interfaces.AgentCollectionRequesterInterface,
	agentIdentitySettings *settings.AgentIdentitySettings,
) *AgentCollectionMembershipVerifier {
	return &AgentCollectionMembershipVerifier{
		agentCollectionRequester: agentCollectionRequester,
		ttl:                      agentIdentitySettings.Collections.CacheTtl,
		now:                      time.Now,
		memberships:              map[collectionMembershipKey]collectionMembership{},
	}
}

func (v *AgentCollectionMembershipVerifier) IsMember(
	chainId string,
	collection common.Address,
	address common.Address,
) (bool, error) {
	key := collectionMembershipKey{chainId: chainId, collection: collection, address: address}
	if member, found := v.cached(key); found {
		return member, nil
	}

	tokenId, err := v.agentCollectionRequester.AddressToTokenId(
		chainId,
		collection,
		enums.AddressTypeEvm,
		strings.ToLower(address.Hex()),
	)
	if err != nil {
		return false, err
	}

	member := tokenId != 0
	v.store(key, member)
	return member, nil
}

func (v *AgentCollectionMembershipVerifier) cached(key collectionMembershipKey) (bool, bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	entry, found := v.memberships[key]
	if !found || !v.now().Before(entry.expiresAt) {
		return false, false
	}
	return entry.member, true
}

// store purges at most once per TTL and stops caching when full.
func (v *AgentCollectionMembershipVerifier) store(key collectionMembershipKey, member bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	now := v.now()
	if !now.Before(v.lastPurge.Add(v.ttl)) {
		for k, entry := range v.memberships {
			if !now.Before(entry.expiresAt) {
				delete(v.memberships, k)
			}
		}
		v.lastPurge = now
	}
	if len(v.memberships) >= maxCollectionMemberships {
		return
	}
	v.memberships[key] = collectionMembership{member: member, expiresAt: now.Add(v.ttl)}
}
