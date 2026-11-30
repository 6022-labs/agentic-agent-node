package interfaces

import "github.com/ethereum/go-ethereum/common"

// AgentCollectionMembershipVerifierInterface tells whether a wallet is registered as an agent of a collection.
type AgentCollectionMembershipVerifierInterface interface {
	// IsMember reports whether address is an agent wallet of collection; failed reads are not cached.
	IsMember(chainId string, collection common.Address, address common.Address) (bool, error)
}
